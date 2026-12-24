pacman -Q | grep -E 'nvidia|linux-cachyos'
sudo journalctl -k -b -1 | grep -E 'NVRM|Xid|btreeUnlink|blocked on|rtw' | tail -40
