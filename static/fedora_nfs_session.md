# Fedora Linux Cheat Sheet: Rust, Neovim & NFS

Nov 4, 2026 · @Hugh A Jamieson Jr

## Shell startup files (zsh)

Put PATH and environment setup in `~/.zshenv`, because it is the only file every zsh reads, including non-interactive ones.

| File | Read by | Use it for |
| --- | --- | --- |
| `~/.zshenv` | Every zsh: terminals, scripts, editors' background shells | PATH, environment variables (rustup puts `. "$HOME/.cargo/env"` here) |
| `~/.zprofile` | Login shells | Login-time setup; on macOS, PATH goes here because `path_helper` in `/etc/zprofile` reorders PATH after `.zshenv` |
| `~/.zshrc` | Interactive shells | Aliases, prompt, key bindings |

| Command | What it does |
| --- | --- |
| `grep -n cargo ~/.zshenv ~/.zprofile ~/.zshrc` | Find which startup file already sets something |
| `zsh -c 'which cargo'` | Test from a non-interactive shell (skips `.zshrc`, reads `.zshenv`) |
| `rustup doc --book` | Open *The Rust Programming Language* offline |

## Neovim clipboard

Two pieces: a clipboard provider (`wl-copy` on Wayland, `xclip` on X11) and `vim.opt.clipboard = "unnamedplus"` in `~/.config/nvim/init.lua`.

| Command | What it does |
| --- | --- |
| `echo $XDG_SESSION_TYPE` | Shows `wayland` or `x11` |
| `:checkhealth vim.provider` | Shows which clipboard tool Neovim found |
| `"+yy` / `"+p` | Yank / paste using the system clipboard explicitly |
| `:set clipboard?` | Show an option's current value |
| `:echo $MYVIMRC` | Show which config file Neovim loaded |
| `:messages` | See startup errors |

Lua gotcha: an unquoted word like `unnamedplus` is an undefined variable, which is silently `nil`. No error, the option just ends up empty.

## Name resolution and NFS discovery

| Command | What it does |
| --- | --- |
| `rpm -q nfs-utils` | Check whether a package is installed (`nfs-utils` provides `mount.nfs`) |
| `sudo nvim /etc/hosts` | Add a local name, e.g. `192.168.1.2  nas jamnas1` |
| `getent hosts nas` | Ask the system resolver what a name maps to (better than `ping`) |
| `showmount -e nas` | List a server's NFS exports and which clients are allowed |
| `ip -4 addr` | Show this machine's IPv4 addresses |

An export's client list can hold several addresses, a subnet (`192.168.1.0/24`) or `*`. Narrower is safer. If the address comes from DHCP, a router reservation keeps it stable.

## Mounting and inspecting mounts

A mount covers the local directory: while mounted, the path shows the remote filesystem's owner and permissions, not your `mkdir`'s.

| Command | What it does |
| --- | --- |
| `sudo mount -t nfs nas:/volume1/rizzo /mnt/nas/rizzo` | Manual test mount |
| `df -h /mnt/nas/rizzo` | Size and usage of what is mounted there |
| `findmnt /mnt/nas/rizzo` | What is mounted, its type and options (`vers=4.1`, `sec=sys`) |
| `ls -ldn <dir>` | The directory itself (`-d`), numeric owner/group (`-n`) |
| `sudo umount /mnt/nas/rizzo` | Unmount |
| `fuser -vm /mnt/nas/rizzo` | Who is keeping a mount busy (`c` = current directory) |
| `echo $$` | This shell's PID |
| `echo $?` | Last command's exit status (0 = success) |
| `$_` | Last argument of the previous command |

"Device is busy" usually means a shell is parked inside the mount, possibly in another tab or an SSH session.

## Users, UIDs, sessions and processes

NFS with `sec=sys` sends numeric UIDs, not names, so the same person needs the same UID on every machine. Your rizzo is now 1031 on Fedora and the NAS.

| System | First regular UID |
| --- | --- |
| Fedora / most Linux | 1000 |
| macOS | 501 |
| Synology | 1024 and up (assigned by DSM, can't be chosen) |

| Command | What it does |
| --- | --- |
| `id` / `id <user>` | UID, GID and groups |
| `getent passwd 1031` / `getent group 1031` | Check whether a UID or GID is taken |
| `sudo useradd -m -G wheel tempadmin` | New user with home dir, in the sudo group |
| `sudo passwd tempadmin` | Set a password (new users have none) |
| `su - tempadmin` | Become that user |
| `sudo usermod -u 1031 rizzo` | Change UID; re-owns files in the home dir (user column only) |
| `sudo groupmod -g 1031 rizzo` | Change GID; touches no files |
| `sudo userdel -r tempadmin` | Delete user and home dir |
| `pgrep -u rizzo -l` | Processes owned by a user (`pgrep name` matches process names) |
| `ps -p <pid>` | What a given PID is |
| `loginctl list-sessions` | Who is logged in where (each user also gets a `manager` systemd) |
| `sudo loginctl terminate-user <user>` | End all of a user's sessions |
| `sudo systemctl enable --now sshd` | Start SSH now and at boot |

Change a UID only as a different user with none of the target's processes running.

## Finding and fixing file ownership

Preview with `find ... | wc -l` before changing anything, then rerun the count to confirm 0.

| Command | What it does |
| --- | --- |
| `sudo find / -xdev -uid 1000` | Files owned by UID 1000, staying on one filesystem |
| `sudo find /home /var/tmp -gid 1000 \| wc -l` | Count matches in several places |
| `sudo find /home /var/tmp -gid 1000 -exec chgrp -h rizzo {} +` | Fix group ownership in batches; `-h` changes symlinks themselves |
| `cp file newfile` | Make a copy you own when you can't `chown` |

`-exec ... \;` runs once per file; `-exec ... +` batches, which is far faster on 150,000 files.

## NFS squashing

The server rewrites a client's claimed identity before checking permissions. Your `.73` rule is now "Map root to guest."

| Synology setting | Effect |
| --- | --- |
| No mapping | Client UIDs trusted as-is; client root = NAS root |
| Map root to guest | Only root is remapped (classic root squash) |
| Map all users to admin / guest | Every client user becomes one NAS identity |

The `.55` rule still needs reviewing.

## Filesystem concepts

- **Inode**: holds a file's owner, permissions, size, timestamps and data location, but not its name. `ls -i` shows inode numbers.
- **Directory**: a special file listing name-to-inode entries. Deleting a file edits the directory, so you need write (and execute) permission on the directory, not the file.
- **Sticky bit** (`t`, as on `/tmp`): in that directory you can only delete files you own.
- **Btrfs subvolumes**: `/` and `/home` share one partition and filesystem but have different device numbers, so `find -xdev` treats them as separate.
- **Synology ACLs**: the share's real permissions live in DSM; the `rwx` bits shown over NFS can be misleading.

| Command | What it does |
| --- | --- |
| `lsblk` | Disks, partitions and mount points |
| `findmnt / /home` | Shows the same device with different `subvol=` options |
| `stat -c '%d %n' / /home` | Device numbers, which `-xdev` compares |
| `ls -ld /tmp` | See the sticky bit |

## fstab and systemd automount

Your working line in `/etc/fstab`:

```
nas:/volume1/rizzo /mnt/nas/rizzo nfs _netdev,nofail,x-systemd.automount 0 0
```

| Option | Purpose |
| --- | --- |
| `_netdev` | Wait for the network before mounting |
| `nofail` | Keep booting if the NAS is down |
| `x-systemd.automount` | Mount on first access instead of at boot |
| `x-systemd.idle-timeout=` | Optional: unmount after idle time |

1. `sudo cp /etc/fstab /etc/fstab.bak`
2. Edit fstab
3. `sudo systemctl daemon-reload`
4. `sudo mount -a` tests the line, but mounts immediately and bypasses automount
5. To test automount: `sudo umount` the share, then `sudo systemctl start mnt-nas-rizzo.automount`
6. `findmnt` shows `autofs` (source `systemd-1`); after `ls`, an `nfs4` layer appears underneath

systemd unit names come from the path with slashes turned into dashes. `systemctl status mnt-nas-rizzo.automount` checks it.

## Lessons learned

- Test manually before making anything permanent.
- Preview a destructive command's scope with a count first.
- Check exit status with `echo $?` rather than assuming.
- Names are lookups; NFS and the kernel work in numbers.
- When a count doesn't change, do the arithmetic before concluding anything.
- Back up config files before editing them.
