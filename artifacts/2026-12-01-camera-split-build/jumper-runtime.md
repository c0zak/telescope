# Jumper runtime audit

Read-only inspection through gate; no device opens, installations, module loading or configuration changes. This runtime audit is separate from local build prerequisites.

## Reproduction

```sh
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o ForwardAgent=no -o ControlMaster=no -o ControlPath=none -o ConnectTimeout=10 gate 'ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o ForwardAgent=no -o ControlMaster=no -o ControlPath=none -o ConnectTimeout=10 jumper '"'"'date --iso-8601=seconds
hostname
cat /etc/os-release
uname -m
ldd --version | head -n 1
id
command -v ffmpeg v4l2-ctl v4l2loopback-ctl modinfo lsmod
ffmpeg -version | head -n 3
v4l2-ctl --version
ldconfig -p | rg '"'"'"'"'"'"'"'"'lib(GL|X11|Xcursor|Xrandr|Xinerama|Xi|Xxf86vm)\.so'"'"'"'"'"'"'"'"' || ldconfig -p | grep -E '"'"'"'"'"'"'"'"'lib(GL|X11|Xcursor|Xrandr|Xinerama|Xi|Xxf86vm)\.so'"'"'"'"'"'"'"'"'
lsmod | grep -E '"'"'"'"'"'"'"'"'^v4l2loopback|^videodev|^uvcvideo'"'"'"'"'"'"'"'"'
modinfo v4l2loopback
ls -l /dev/v4l/by-id /dev/serial/by-id
'"'"''
```

## Output

```text
2026-12-01T22:36:27+03:00
motchenko-nix
PRETTY_NAME="Ubuntu 24.04.5 LTS"
NAME="Ubuntu"
VERSION_ID="24.04"
VERSION="24.04.5 LTS (Noble Numbat)"
VERSION_CODENAME=noble
ID=ubuntu
ID_LIKE=debian
HOME_URL="https://www.ubuntu.com/"
SUPPORT_URL="https://help.ubuntu.com/"
BUG_REPORT_URL="https://bugs.launchpad.net/ubuntu/"
PRIVACY_POLICY_URL="https://www.ubuntu.com/legal/terms-and-policies/privacy-policy"
UBUNTU_CODENAME=noble
LOGO=ubuntu-logo
x86_64
ldd (Ubuntu GLIBC 2.39-0ubuntu8.12) 2.39
uid=1000(vmotchenko) gid=1000(vmotchenko) groups=1000(vmotchenko),4(adm),20(dialout),24(cdrom),27(sudo),30(dip),46(plugdev),100(users),114(lpadmin),984(docker)
/usr/bin/ffmpeg
/usr/bin/v4l2-ctl
/usr/sbin/modinfo
/usr/sbin/lsmod
ffmpeg version 6.1.1-3ubuntu5 Copyright (c) 2000-2023 the FFmpeg developers
built with gcc 13 (Ubuntu 13.2.0-23ubuntu3)
configuration: --prefix=/usr --extra-version=3ubuntu5 --toolchain=hardened --libdir=/usr/lib/x86_64-linux-gnu --incdir=/usr/include/x86_64-linux-gnu --arch=amd64 --enable-gpl --disable-stripping --disable-omx --enable-gnutls --enable-libaom --enable-libass --enable-libbs2b --enable-libcaca --enable-libcdio --enable-libcodec2 --enable-libdav1d --enable-libflite --enable-libfontconfig --enable-libfreetype --enable-libfribidi --enable-libglslang --enable-libgme --enable-libgsm --enable-libharfbuzz --enable-libmp3lame --enable-libmysofa --enable-libopenjpeg --enable-libopenmpt --enable-libopus --enable-librubberband --enable-libshine --enable-libsnappy --enable-libsoxr --enable-libspeex --enable-libtheora --enable-libtwolame --enable-libvidstab --enable-libvorbis --enable-libvpx --enable-libwebp --enable-libx265 --enable-libxml2 --enable-libxvid --enable-libzimg --enable-openal --enable-opencl --enable-opengl --disable-sndio --enable-libvpl --disable-libmfx --enable-libdc1394 --enable-libdrm --enable-libiec61883 --enable-chromaprint --enable-frei0r --enable-ladspa --enable-libbluray --enable-libjack --enable-libpulse --enable-librabbitmq --enable-librist --enable-libsrt --enable-libssh --enable-libsvtav1 --enable-libx264 --enable-libzmq --enable-libzvbi --enable-lv2 --enable-sdl2 --enable-libplacebo --enable-librav1e --enable-pocketsphinx --enable-librsvg --enable-libjxl --enable-shared
v4l2-ctl 1.26.1
	libX11.so.6 (libc6,x86-64) => /lib/x86_64-linux-gnu/libX11.so.6
	libX11.so.6 (libc6) => /lib/i386-linux-gnu/libX11.so.6
	libX11.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libX11.so
	libXxf86vm.so.1 (libc6,x86-64) => /lib/x86_64-linux-gnu/libXxf86vm.so.1
	libXxf86vm.so.1 (libc6) => /lib/i386-linux-gnu/libXxf86vm.so.1
	libXxf86vm.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libXxf86vm.so
	libXrandr.so.2 (libc6,x86-64) => /lib/x86_64-linux-gnu/libXrandr.so.2
	libXrandr.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libXrandr.so
	libXinerama.so.1 (libc6,x86-64) => /lib/x86_64-linux-gnu/libXinerama.so.1
	libXinerama.so.1 (libc6) => /lib/i386-linux-gnu/libXinerama.so.1
	libXinerama.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libXinerama.so
	libXi.so.6 (libc6,x86-64) => /lib/x86_64-linux-gnu/libXi.so.6
	libXi.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libXi.so
	libXcursor.so.1 (libc6,x86-64) => /lib/x86_64-linux-gnu/libXcursor.so.1
	libXcursor.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libXcursor.so
	libGL.so.1 (libc6,x86-64) => /lib/x86_64-linux-gnu/libGL.so.1
	libGL.so.1 (libc6) => /lib/i386-linux-gnu/libGL.so.1
	libGL.so (libc6,x86-64) => /lib/x86_64-linux-gnu/libGL.so
uvcvideo              143360  0
videodev              368640  2 videobuf2_v4l2,uvcvideo
filename:       /lib/modules/7.0.0-42-generic/ubuntu/dkms/v4l2loopback/v4l2loopback.ko.zst
alias:          char-major-10-255
license:        GPL
version:        0.15.3
author:         Vasily Levin, IOhannes m zmoelnig <zmoelnig@iem.at>,Stefan Diewald,Anton Novikovet al.
description:    V4L2 loopback video device
srcversion:     7B773B9EB594AD896DAD368
depends:        videodev
name:           v4l2loopback
retpoline:      Y
vermagic:       7.0.0-42-generic SMP preempt mod_unload modversions 
sig_id:         PKCS#7
signer:         Canonical Ltd. Kernel Module Signing
sig_key:        E9:DF:13:0F:92:92:A9:B7
sig_hashalgo:   sha512
signature:      B0:7E:8E:89:C5:74:20:8E:36:3E:F7:3D:C7:8D:B5:2B:C8:F8:CD:DF:
		BE:D8:9B:4A:B8:64:EB:23:59:E3:5A:0C:76:0C:81:59:DD:E9:3B:5F:
		09:18:E9:D4:B4:3F:F6:28:03:E0:39:52:43:31:E8:98:8A:28:7F:B1:
		AD:B9:64:4F:92:DA:F6:BD:50:65:86:24:8B:51:33:F2:74:B2:CB:18:
		DC:DF:38:4B:21:B8:C1:B0:C8:BC:07:D1:6B:7A:FF:E3:71:1D:12:8A:
		7F:8A:70:16:1C:69:57:0E:41:07:D1:73:48:2A:5A:21:20:74:79:A4:
		77:F6:E8:E9:06:35:78:B7:45:EC:BA:F8:FC:CF:F4:A1:FC:F1:C2:AE:
		E5:48:B0:B7:CF:3A:E5:4D:B4:F7:6A:86:27:5E:A2:95:F9:2F:F6:AE:
		2D:DB:40:DD:AE:C2:15:AC:4D:F3:0C:68:DC:C5:E7:3B:DB:D2:21:54:
		5B:48:06:A3:AC:1B:45:97:50:BA:9E:BB:D0:1B:5E:85:DE:2B:D3:04:
		7F:EF:26:6B:2A:2B:42:7A:30:30:D1:08:1C:39:0D:14:73:50:EB:DA:
		D3:DE:A4:DE:CC:32:DC:CA:3F:5F:FF:E3:89:73:8E:C8:83:8E:49:A9:
		58:82:1B:29:6A:6C:2F:E9:6A:8B:6A:F2:79:24:03:37:4E:ED:96:DA:
		C5:07:3B:9B:80:DB:5D:58:4D:27:CB:C9:DF:48:D3:4B:C0:82:39:73:
		15:36:7F:86:63:0E:81:87:3C:50:FE:44:1F:D7:D6:11:AD:2C:32:56:
		D2:29:9F:5F:06:52:74:60:78:0F:78:ED:13:85:FB:0B:98:07:1E:0F:
		D8:62:BD:CB:A8:44:78:63:8A:5E:68:20:31:AF:D2:31:6C:8B:C4:15:
		45:C2:94:BB:36:12:A3:82:B9:B3:E4:3F:76:29:95:DD:C6:72:E2:6B:
		2B:F7:FD:9C:AF:31:EC:5A:FC:44:F1:39:47:4F:7D:C5:FF:0A:31:45:
		29:E3:13:2A:BC:7D:A5:ED:09:38:4F:5A:C5:92:DF:7D:5A:33:FA:5E:
		43:FC:03:22:17:CF:43:C8:32:F8:51:CE:7F:54:A8:31:62:89:DA:CE:
		77:09:1B:C5:A0:D5:99:70:2F:34:91:F6:D9:B6:93:37:BD:41:EC:DE:
		CE:02:B3:3C:22:A5:8D:4C:3A:16:F3:5F:2C:B2:5A:44:9D:8D:EE:B1:
		E4:7C:9F:79:6B:02:AF:BF:79:B7:36:BA:2E:47:84:25:3C:FB:2E:31:
		73:DF:66:EA:AF:B5:43:22:E4:98:4E:A7:BB:B6:D5:95:82:A9:93:58:
		BE:6A:2E:AD:71:5B:04:B9:94:9E:EB:35
parm:           debug:debugging level (higher values == more verbose) (int)
parm:           max_buffers:how many buffers should be allocated [DEFAULT: 2] (int)
parm:           max_openers:how many users can open the loopback device [DEFAULT: 10] (int)
parm:           devices:how many devices should be created (int)
parm:           video_nr:video device numbers (-1=auto, 0=/dev/video0, etc.) (array of int)
parm:           card_label:card labels for each device (array of charp)
parm:           exclusive_caps:whether to announce OUTPUT/CAPTURE capabilities exclusively or not  [DEFAULT: 0] (array of bool)
parm:           max_width:maximum allowed frame width [DEFAULT: 8192] (int)
parm:           max_height:maximum allowed frame height [DEFAULT: 8192] (int)
/dev/serial/by-id:
total 0
lrwxrwxrwx 1 root root 13 Dec  1 21:46 usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00 -> ../../ttyACM0

/dev/v4l/by-id:
total 0
lrwxrwxrwx 1 root root 12 Nov 11 21:53 usb-046d_0825_A154D9C0-video-index0 -> ../../video4
lrwxrwxrwx 1 root root 12 Nov 11 21:53 usb-046d_0825_A154D9C0-video-index1 -> ../../video5
lrwxrwxrwx 1 root root 12 Nov 11 21:53 usb-8SSC21K64624V1SR51725M4_Integrated_Camera_0001-video-index0 -> ../../video2
lrwxrwxrwx 1 root root 12 Nov 11 21:53 usb-8SSC21K64624V1SR51725M4_Integrated_Camera_0001-video-index1 -> ../../video1
lrwxrwxrwx 1 root root 12 Dec  1 21:46 usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 -> ../../video6
lrwxrwxrwx 1 root root 12 Dec  1 21:46 usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index1 -> ../../video7
zsh:10: command not found: rg
```

SSH exit code:0

## Compatibility constraint

Local Debian13 uses glibc2.41; target runtime version is reported above. A CGO/Fyne executable built locally must have its required GLIBC symbols checked with readelf against target libraries; compatibility is not yet established. No build toolchain needs to be installed on jumper merely to run a compatible binary.

## Device permissions (no device opens)

```sh
ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o ForwardAgent=no -o ControlMaster=no -o ControlPath=none -o ConnectTimeout=10 gate 'ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o ForwardAgent=no -o ControlMaster=no -o ControlPath=none -o ConnectTimeout=10 jumper '"'"'stat -c '"'"'"'"'"'"'"'"'%n %A %U:%G'"'"'"'"'"'"'"'"' /dev/video6 /dev/video7 /dev/ttyACM0
if command -v getfacl >/dev/null; then getfacl -p /dev/video6 /dev/video7 /dev/ttyACM0; fi
command -v v4l2loopback-ctl || true
uname -r
'"'"''
```

```text
/dev/video6 crw-rw---- root:video
/dev/video7 crw-rw---- root:video
/dev/ttyACM0 crw-rw---- root:dialout
# file: /dev/video6
# owner: root
# group: video
user::rw-
user:vmotchenko:rw-
group::rw-
mask::rw-
other::---

# file: /dev/video7
# owner: root
# group: video
user::rw-
user:vmotchenko:rw-
group::rw-
mask::rw-
other::---

# file: /dev/ttyACM0
# owner: root
# group: dialout
user::rw-
group::rw-
other::---

7.0.0-42-generic
```

## Confirmed runtime summary

Target is Ubuntu24.04.5LTS x86_64, glibc2.39-0ubuntu8.12, kernel7.0.0-42-generic. Requested64-bit GL/X11/Xcursor/Xrandr/Xinerama/Xi/Xxf86vm runtime libraries are present. FFmpeg6.1.1-3ubuntu5 and v4l2-ctl1.26.1 are installed. v4l2loopback0.15.3 module exists for the running kernel but is not loaded; v4l2loopback-ctl is absent from PATH. This audit did not provision a virtual device or establish a usable loopback output.

vmotchenko has camera read/write access through named ACLs on video6/video7 despite not being in the video group; ttyACM0 access follows existing dialout membership. These are current permissions, not a promise for future service identities or headless sessions. No permissions were changed.

## Executable ABI follow-up

See [binary-compatibility.md](binary-compatibility.md): exact built SHA256a50eaabb0d2d4e3a2ffe109d0ad0582228d88619b9ef841fd2cd92ecbb4dee24 passed static ABI preflight against jumperglibc2.39, including all112 imported GLIBC symbol/version pairs and checkedGL/X11 SONAMEs. No remote application launch or deployment occurred; runtime behavior remains untested there.

Focused --info rebuild: currentbinarySHA256`8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`,32449488bytes. LocalABIcomparisonmatched the previous112symbol/versionimports andDT_NEEDEDexactly;targetABIpreflight remains applicable without anotherremoteaudit.See[binary-compatibility.md](binary-compatibility.md).
