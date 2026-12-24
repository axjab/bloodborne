package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

// Compares the game folder with a clean CUSA03173 that has update 1.09.

// cleanImage is the SHA-256 of the 1.09 program as it is loaded into memory,
// the same value Nightwatch checks (kSupportedImage in engine/start/prepare.cpp).
// Unlike a checksum of eboot.bin, it does not depend on the dump tool.
const cleanImage = "071df19c8880086d97182dbc057bc8cb37badaca57d9112683836b24a0444c0a"

// cleanSums lists every file in checkedFolders, in the format of sha256sum.
// docs/03-game-files-checklist.md says how it was made.
//
//go:embed game-1.09.sha256.gz
var cleanSums []byte

// sce_sys is left out: dump tools write different files there.
var checkedFolders = []string{"sce_module", "dvdroot_ps4"}

// progress counts the bytes checked so far, for the live view.
type progress struct{ done, total atomic.Uint64 }

type integrity struct {
	matching, read          int // read: checked now instead of taken from the cache
	missing, changed, extra []string
}

func (p *progress) percent() (n int, ok bool) {
	total := p.total.Load()
	if total == 0 {
		return 0, false
	}
	return int(p.done.Load() * 100 / total), true
}

func readSums() (map[string]string, error) {
	z, err := gzip.NewReader(bytes.NewReader(cleanSums))
	if err != nil {
		return nil, err
	}
	sums := map[string]string{}
	lines := bufio.NewScanner(z)
	for lines.Scan() {
		sum, path, ok := strings.Cut(lines.Text(), "  ")
		if !ok {
			return nil, errors.New("bad line in the checksum list")
		}
		sums[path] = sum
	}
	return sums, lines.Err()
}

// stamp identifies a file's contents without reading them. Any write changes
// the change time, which, unlike the modification time, cannot be set back.
type stamp struct {
	inode               uint64
	size, mtime, change int64
}

func stampOf(path string) (stamp, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return stamp{}, err
	}
	return stamp{st.Ino, st.Size, st.Mtim.Nano(), st.Ctim.Nano()}, nil
}

const cacheLine = "%s %d %d %d %d\n"

// readCache returns the checksums of the last check. A missing or damaged
// cache only means that more files are read again.
func readCache(path string) map[stamp]string {
	cache := map[stamp]string{}
	data, _ := os.ReadFile(path)
	for line := range strings.Lines(string(data)) {
		var s stamp
		var sum string
		if _, err := fmt.Sscanf(line, cacheLine, &sum, &s.inode, &s.size, &s.mtime, &s.change); err == nil {
			cache[s] = sum
		}
	}
	return cache
}

// writeCache replaces the cache in one step, so an interrupted run cannot
// leave half of one.
func writeCache(path string, stamps []stamp, sums []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b bytes.Buffer
	for i, s := range stamps {
		if sums[i] != "" {
			fmt.Fprintf(&b, cacheLine, sums[i], s.inode, s.size, s.mtime, s.change)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "sums-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails once renamed
	_, err = tmp.Write(b.Bytes())
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// checkFiles compares every game file with the list. Files that changed since
// the last check are read, on all processor threads; with full, all 29 GB are.
func checkFiles(game, cachePath string, full bool, p *progress) (integrity, error) {
	var res integrity
	sums, err := readSums()
	if err != nil {
		return res, err
	}
	cache := map[stamp]string{}
	if !full {
		cache = readCache(cachePath)
	}
	var paths, found []string // found: the checksum of each path, "" until known
	var stamps []stamp
	for _, folder := range checkedFolders {
		root, err := filepath.EvalSymlinks(filepath.Join(game, folder))
		if err != nil {
			return res, err
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel := folder + strings.TrimPrefix(path, root)
			if _, ok := sums[rel]; !ok {
				res.extra = append(res.extra, rel)
				return nil
			}
			s, err := stampOf(path)
			if err != nil {
				return err
			}
			sum := cache[s]
			if sum == "" {
				res.read++
				p.total.Add(uint64(s.size))
			}
			paths, stamps, found = append(paths, rel), append(stamps, s), append(found, sum)
			return nil
		})
		if err != nil {
			return res, err
		}
	}

	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 1<<20)
			for {
				i := int(next.Add(1)) - 1
				if i >= len(paths) {
					return
				}
				if found[i] == "" {
					// An unreadable file keeps "" and counts as different.
					found[i], _ = fileSum(filepath.Join(game, paths[i]), buf, p)
				}
			}
		}()
	}
	wg.Wait()
	if res.read > 0 {
		// Without a cache the next check is only slower, so this may fail.
		_ = writeCache(cachePath, stamps, found)
	}

	for i, path := range paths {
		if found[i] == sums[path] {
			res.matching++
		} else {
			res.changed = append(res.changed, path)
		}
		delete(sums, path)
	}
	for path := range sums {
		res.missing = append(res.missing, path)
	}
	slices.Sort(res.missing)
	slices.Sort(res.changed)
	return res, nil
}

func fileSum(path string, buf []byte, p *progress) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	for {
		n, err := f.Read(buf)
		h.Write(buf[:n])
		p.done.Add(uint64(n))
		if err == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

var errProgram = errors.New("not a decrypted PS4 program")

// imageSum is the SHA-256 of the program in eboot.bin as loaded into memory:
// its loadable segments at their addresses, with zeros between them. The file
// is an ELF, usually inside a SELF, which stores the segments elsewhere.
func imageSum(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	le := binary.LittleEndian
	// part is data[off:off+n], or nil when that is not all there.
	part := func(off, n uint64) []byte {
		if off > uint64(len(data)) || n > uint64(len(data))-off {
			return nil
		}
		return data[off : off+n]
	}

	var elf uint64
	stored := map[uint64]uint64{} // program header number -> offset in the file
	isSELF := bytes.HasPrefix(data, []byte{0x4f, 0x15, 0x3d, 0x1d})
	if isSELF {
		head := part(0, 32)
		if head == nil {
			return "", errProgram
		}
		count := uint64(le.Uint16(head[24:]))
		for i := range count {
			entry := part(32+32*i, 32)
			if entry == nil {
				return "", errProgram
			}
			const encrypted, compressed, hasData = 0x2, 0x8, 0x800
			flags := le.Uint64(entry)
			if flags&hasData == 0 {
				continue
			}
			if flags&(encrypted|compressed) != 0 {
				return "", errProgram
			}
			stored[flags>>20&0xfff] = le.Uint64(entry[8:])
		}
		elf = 32 + 32*count
	}

	head := part(elf, 64)
	if head == nil || !bytes.HasPrefix(head, []byte("\x7fELF")) {
		return "", errProgram
	}
	type segment struct {
		addr uint64
		data []byte
	}
	var segments []segment
	var end uint64
	for i := range uint64(le.Uint16(head[56:])) {
		ph := part(elf+le.Uint64(head[32:])+56*i, 56)
		if ph == nil {
			return "", errProgram
		}
		const load, relro = 1, 0x61000010
		if kind := le.Uint32(ph); kind != load && kind != relro {
			continue
		}
		off, addr := le.Uint64(ph[8:]), le.Uint64(ph[16:])
		fileSize, memSize := le.Uint64(ph[32:]), le.Uint64(ph[40:])
		if isSELF {
			var ok bool
			if off, ok = stored[i]; !ok {
				return "", errProgram
			}
		}
		body := part(off, fileSize)
		if body == nil || memSize < fileSize || addr > gib || memSize > gib {
			return "", errProgram
		}
		segments = append(segments, segment{addr, body})
		end = max(end, addr+memSize)
	}
	image := make([]byte, end)
	for _, s := range segments {
		copy(image[s.addr:], s.data)
	}
	sum := sha256.Sum256(image)
	return hex.EncodeToString(sum[:]), nil
}
