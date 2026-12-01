# Local build/test environment

Date: 2026-12-01T19:34:50.326117+00:00

User explicitly approved local package installation. Owner: tycho_brahe; no remote host changes. AGENTS.md read. Debian GNU/Linux 13.7 (trixie), amd64; uid1000 codex with passwordless sudo. No Go/GCC binaries present before install. Existing apt lists resolve every requested package; apt update not required. No package removal or upgrade in simulated plan; no network configuration changes or kernel/loopback driver installation. Mesa userspace libraries are explicitly approved prerequisites.

## Reproduction

```sh
sudo -n true
apt-cache policy golang gcc libc6-dev pkg-config libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev ffmpeg v4l-utils xvfb xauth libgl1-mesa-dri
apt-get -s --no-install-recommends install golang gcc libc6-dev pkg-config libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev ffmpeg v4l-utils xvfb xauth libgl1-mesa-dri
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -y --no-install-recommends install golang gcc libc6-dev pkg-config libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev ffmpeg v4l-utils xvfb xauth libgl1-mesa-dri
```

## Simulated package plan

```text
NOTE: This is only a simulation!
      apt-get needs root privileges for real execution.
      Keep also in mind that locking is deactivated,
      so don't depend on the relevance to the real current situation!
Reading package lists...
Building dependency tree...
Reading state information...
xauth is already the newest version (1:1.1.2-1.1).
xauth set to manually installed.
The following additional packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu fontconfig fontconfig-config
  fonts-dejavu-core fonts-dejavu-mono gcc-14 gcc-14-x86-64-linux-gnu
  gcc-x86-64-linux-gnu golang-1.24 golang-1.24-doc golang-1.24-go
  golang-1.24-src golang-doc golang-go golang-src libaom3 libasan8 libass9
  libasyncns0 libavc1394-0 libavcodec61 libavdevice61 libavfilter10
  libavformat61 libavutil59 libbinutils libblas3 libbluray2 libbs2b0
  libc-dev-bin libcaca0 libcairo-gobject2 libcairo2 libcc1-0 libcdio-cdda2t64
  libcdio-paranoia2t64 libcdio19t64 libchromaprint1 libcjson1 libcodec2-1.2
  libcrypt-dev libctf-nobfd0 libctf0 libdatrie1 libdav1d7 libdc1394-25
  libdecor-0-0 libdeflate0 libdrm-amdgpu1 libdrm-common libdrm-intel1 libdrm2
  libdvdnav4 libdvdread8t64 libegl-dev libegl-mesa0 libegl1 libfftw3-double3
  libflac14 libflite1 libfontconfig1 libfontenc1 libfribidi0 libgbm1
  libgcc-14-dev libgdk-pixbuf-2.0-0 libgdk-pixbuf2.0-common libgfortran5
  libgl-dev libgl1 libgles-dev libgles1 libgles2 libglvnd-core-dev
  libglvnd-dev libglvnd0 libglx-dev libglx-mesa0 libglx0 libgme0 libgomp1
  libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0 libhwy1t64
  libice6 libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0
  libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0
  libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6
  libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0 libopenal-data
  libopenal1 libopengl-dev libopengl0 libopenjp2-7 libopenmpt0t64 libopus0
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0
  libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3
  libpostproc58 libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11
  librist4 librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0
  libsensors-config libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3
  libsm6 libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-xcb1 libx264-164 libx265-215
  libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0 libxcb-randr0
  libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1 libxcb-xfixes0
  libxcb1-dev libxcursor1 libxdmcp-dev libxext-dev libxfixes-dev libxfixes3
  libxfont2 libxi6 libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1 libxt6t64 libxv1
  libxvidcore4 libxxf86vm1 libz3-4 libzimg2 libzix-0-0 libzmq5 libzvbi-common
  libzvbi0t64 linux-libc-dev mesa-libgallium ocl-icd-libopencl1 pkgconf
  pkgconf-bin rpcsvc-proto x11-common x11-xkb-utils x11proto-dev
  xorg-sgml-doctools xserver-common xtrans-dev
Suggested packages:
  binutils-doc gprofng-gui binutils-gold cpp-doc gcc-14-locales cpp-14-doc
  ffmpeg-doc gcc-multilib make manpages-dev autoconf automake libtool flex
  bison gdb gcc-doc gcc-14-multilib gcc-14-doc gdb-x86-64-linux-gnu bzr | brz
  mercurial subversion libcuda1 libnvcuvid1 libnvidia-encode1 libbluray-bdj
  libc-devtools glibc-doc libdvdcss2 libfftw3-bin libfftw3-dev jackd2
  liblcms2-utils libportaudio2 libsndio7.0 opus-tools pulseaudio
  libraw1394-doc librsvg2-bin xdg-utils lm-sensors serdi sordi speex
  libx11-doc libxcb-doc libxext-doc opencl-icd
Recommended packages:
  g++ libaacs0 manpages-dev default-libdecor-0-plugin-1 | libdecor-0-plugin-1
  libgdk-pixbuf2.0-bin pocketsphinx-en-us librsvg2-common va-driver-all
  | va-driver vdpau-driver-all | vdpau-driver mesa-vulkan-drivers | vulkan-icd
  xfonts-base
The following NEW packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu ffmpeg fontconfig
  fontconfig-config fonts-dejavu-core fonts-dejavu-mono gcc gcc-14
  gcc-14-x86-64-linux-gnu gcc-x86-64-linux-gnu golang golang-1.24
  golang-1.24-doc golang-1.24-go golang-1.24-src golang-doc golang-go
  golang-src libaom3 libasan8 libass9 libasyncns0 libavc1394-0 libavcodec61
  libavdevice61 libavfilter10 libavformat61 libavutil59 libbinutils libblas3
  libbluray2 libbs2b0 libc-dev-bin libc6-dev libcaca0 libcairo-gobject2
  libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64 libcdio19t64
  libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev libctf-nobfd0 libctf0
  libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0 libdeflate0 libdrm-amdgpu1
  libdrm-common libdrm-intel1 libdrm2 libdvdnav4 libdvdread8t64 libegl-dev
  libegl-mesa0 libegl1 libfftw3-double3 libflac14 libflite1 libfontconfig1
  libfontenc1 libfribidi0 libgbm1 libgcc-14-dev libgdk-pixbuf-2.0-0
  libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1 libgl1-mesa-dev
  libgl1-mesa-dri libgles-dev libgles1 libgles2 libglvnd-core-dev libglvnd-dev
  libglvnd0 libglx-dev libglx-mesa0 libglx0 libgme0 libgomp1 libgprofng0
  libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0 libhwy1t64 libice6
  libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0 libjpeg62-turbo
  libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0 libllvm19 liblsan0
  libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6 libmpg123-0t64 libmysofa1
  libnorm1t64 libnuma1 libogg0 libopenal-data libopenal1 libopengl-dev
  libopengl0 libopenjp2-7 libopenmpt0t64 libopus0 libpango-1.0-0
  libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0 libpgm-5.3-0t64
  libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3 libpostproc58
  libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11 librist4
  librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0 libsensors-config
  libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3 libsm6
  libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-dev libx11-xcb1 libx264-164
  libx265-215 libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0
  libxcb-randr0 libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1
  libxcb-xfixes0 libxcb1-dev libxcursor-dev libxcursor1 libxdmcp-dev
  libxext-dev libxfixes-dev libxfixes3 libxfont2 libxi-dev libxi6
  libxinerama-dev libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr-dev libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1
  libxt6t64 libxv1 libxvidcore4 libxxf86vm-dev libxxf86vm1 libz3-4 libzimg2
  libzix-0-0 libzmq5 libzvbi-common libzvbi0t64 linux-libc-dev mesa-libgallium
  ocl-icd-libopencl1 pkg-config pkgconf pkgconf-bin rpcsvc-proto v4l-utils
  x11-common x11-xkb-utils x11proto-dev xorg-sgml-doctools xserver-common
  xtrans-dev xvfb
0 upgraded, 263 newly installed, 0 to remove and 0 not upgraded.
Inst libsframe1 (2.44-3 Debian:13.7/stable [amd64])
Inst binutils-common (2.44-3 Debian:13.7/stable [amd64])
Inst libbinutils (2.44-3 Debian:13.7/stable [amd64])
Inst libgprofng0 (2.44-3 Debian:13.7/stable [amd64])
Inst libctf-nobfd0 (2.44-3 Debian:13.7/stable [amd64])
Inst libctf0 (2.44-3 Debian:13.7/stable [amd64])
Inst binutils-x86-64-linux-gnu (2.44-3 Debian:13.7/stable [amd64])
Inst binutils (2.44-3 Debian:13.7/stable [amd64])
Inst libisl23 (0.27-1 Debian:13.7/stable [amd64])
Inst libmpfr6 (4.2.2-1 Debian:13.7/stable [amd64])
Inst libmpc3 (1.3.1-1+b3 Debian:13.7/stable [amd64])
Inst cpp-14-x86-64-linux-gnu (14.2.0-19 Debian:13.7/stable [amd64])
Inst cpp-14 (14.2.0-19 Debian:13.7/stable [amd64])
Inst cpp-x86-64-linux-gnu (4:14.2.0-1 Debian:13.7/stable [amd64])
Inst cpp (4:14.2.0-1 Debian:13.7/stable [amd64])
Inst libaom3 (3.12.1-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libdrm-common (2.4.124-2 Debian:13.7/stable [all])
Inst libdrm2 (2.4.124-2 Debian:13.7/stable [amd64])
Inst libva2 (2.22.0-3 Debian:13.7/stable [amd64])
Inst libva-drm2 (2.22.0-3 Debian:13.7/stable [amd64])
Inst libx11-xcb1 (2:1.8.12-1 Debian:13.7/stable [amd64])
Inst libxcb-dri3-0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxfixes3 (1:6.0.0-2+b4 Debian:13.7/stable [amd64])
Inst libva-x11-2 (2.22.0-3 Debian:13.7/stable [amd64])
Inst libvdpau1 (1.5-3+b1 Debian:13.7/stable [amd64])
Inst libvpl2 (1:2.14.0-1+b1 Debian:13.7/stable [amd64])
Inst ocl-icd-libopencl1 (2.3.3-1 Debian:13.7/stable [amd64])
Inst libavutil59 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst fonts-dejavu-mono (2.37-8 Debian:13.7/stable [all])
Inst fonts-dejavu-core (2.37-8 Debian:13.7/stable [all])
Inst fontconfig-config (2.15.0-2.3 Debian:13.7/stable [amd64])
Inst libfontconfig1 (2.15.0-2.3 Debian:13.7/stable [amd64])
Inst libpixman-1-0 (0.44.0-3 Debian:13.7/stable [amd64])
Inst libxcb-render0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxcb-shm0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxrender1 (1:0.9.12-1 Debian:13.7/stable [amd64])
Inst libcairo2 (1.18.4-1+b1 Debian:13.7/stable [amd64])
Inst libcodec2-1.2 (1.2.0-3 Debian:13.7/stable [amd64])
Inst libdav1d7 (1.5.1-1 Debian:13.7/stable [amd64])
Inst libgsm1 (1.0.22-1+b2 Debian:13.7/stable [amd64])
Inst libhwy1t64 (1.2.0-2+b2 Debian:13.7/stable [amd64])
Inst liblcms2-2 (2.16-2+deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libjxl0.11 (0.11.2-0.1~deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libmp3lame0 (3.100-6+b3 Debian:13.7/stable [amd64])
Inst libopenjp2-7 (2.5.3-2.1~deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libopus0 (1.5.2-2 Debian:13.7/stable [amd64])
Inst librav1e0.7 (0.7.1-9+b2 Debian:13.7/stable [amd64])
Inst libcairo-gobject2 (1.18.4-1+b1 Debian:13.7/stable [amd64])
Inst libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [all])
Inst libjpeg62-turbo (1:2.1.5-4 Debian:13.7/stable [amd64])
Inst libdeflate0 (1.23-2 Debian:13.7/stable [amd64])
Inst libjbig0 (2.1-6.1+b2 Debian:13.7/stable [amd64])
Inst liblerc4 (4.0.0+ds-5 Debian:13.7/stable [amd64])
Inst libsharpyuv0 (1.5.0-0.1 Debian:13.7/stable [amd64])
Inst libwebp7 (1.5.0-0.1 Debian:13.7/stable [amd64])
Inst libtiff6 (4.7.0-3+deb13u3 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libgdk-pixbuf-2.0-0 (2.42.12+dfsg-4+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst fontconfig (2.15.0-2.3 Debian:13.7/stable [amd64])
Inst libfribidi0 (1.0.16-1 Debian:13.7/stable [amd64])
Inst libgraphite2-3 (1.3.14-2+deb13u1 Debian:13.7/stable [amd64])
Inst libharfbuzz0b (10.2.0-1+deb13u1 Debian:13.7/stable [amd64])
Inst libthai-data (0.1.29-2 Debian:13.7/stable [all])
Inst libdatrie1 (0.2.13-3+b1 Debian:13.7/stable [amd64])
Inst libthai0 (0.1.29-2+b1 Debian:13.7/stable [amd64])
Inst libpango-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Inst libpangoft2-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Inst libpangocairo-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Inst librsvg2-2 (2.60.0+dfsg-1 Debian:13.7/stable [amd64])
Inst libshine3 (3.1.1-2+b2 Debian:13.7/stable [amd64])
Inst libsnappy1v5 (1.2.2-1 Debian:13.7/stable [amd64])
Inst libspeex1 (1.2.1-3 Debian:13.7/stable [amd64])
Inst libsvtav1enc2 (2.3.0+dfsg-1 Debian:13.7/stable [amd64])
Inst libgomp1 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libsoxr0 (0.1.3-4+b2 Debian:13.7/stable [amd64])
Inst libswresample5 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libtheoradec1 (1.2.0~alpha1+dfsg-6 Debian:13.7/stable [amd64])
Inst libogg0 (1.3.5-3+b2 Debian:13.7/stable [amd64])
Inst libtheoraenc1 (1.2.0~alpha1+dfsg-6 Debian:13.7/stable [amd64])
Inst libtwolame0 (0.4.0-2+b2 Debian:13.7/stable [amd64])
Inst libvorbis0a (1.3.7-3 Debian:13.7/stable [amd64])
Inst libvorbisenc2 (1.3.7-3 Debian:13.7/stable [amd64])
Inst libvpx9 (1.15.0-2.1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libwebpmux3 (1.5.0-0.1 Debian:13.7/stable [amd64])
Inst libx264-164 (2:0.164.3108+git31e19f9-2+b1 Debian:13.7/stable [amd64])
Inst libnuma1 (2.0.19-1 Debian:13.7/stable [amd64])
Inst libx265-215 (4.1-2 Debian:13.7/stable [amd64])
Inst libxvidcore4 (2:1.3.7-1+b2 Debian:13.7/stable [amd64])
Inst libzvbi-common (0.2.44-1 Debian:13.7/stable [all])
Inst libzvbi0t64 (0.2.44-1 Debian:13.7/stable [amd64])
Inst libavcodec61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libraw1394-11 (2.1.2-2+b2 Debian:13.7/stable [amd64])
Inst libavc1394-0 (0.5.4-5+b2 Debian:13.7/stable [amd64])
Inst libunibreak6 (6.1-3 Debian:13.7/stable [amd64])
Inst libass9 (1:0.17.3-1+deb13u1 Debian:13.7/stable [amd64])
Inst libudfread0 (1.1.2-1+b2 Debian:13.7/stable [amd64])
Inst libbluray2 (1:1.3.4-1+b2 Debian:13.7/stable [amd64])
Inst libchromaprint1 (1.5.1-7 Debian:13.7/stable [amd64])
Inst libdvdread8t64 (6.1.3-2 Debian:13.7/stable [amd64])
Inst libdvdnav4 (6.1.1-3+b1 Debian:13.7/stable [amd64])
Inst libgme0 (0.6.3-7+b2 Debian:13.7/stable [amd64])
Inst libmpg123-0t64 (1.32.10-1+deb13u1 Debian:13.7/stable [amd64])
Inst libvorbisfile3 (1.3.7-3 Debian:13.7/stable [amd64])
Inst libopenmpt0t64 (0.7.13-1+b1 Debian:13.7/stable [amd64])
Inst librabbitmq4 (0.15.0-1+deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libcjson1 (1.7.18-3.1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libmbedcrypto16 (3.6.6-0.1~deb13u1 Debian:13.7/stable [amd64])
Inst librist4 (0.2.11+dfsg-1 Debian:13.7/stable [amd64])
Inst libsrt1.5-gnutls (1.5.4-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libssh-4 (0.11.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libnorm1t64 (1.5.9+dfsg-3.1+b2 Debian:13.7/stable [amd64])
Inst libpgm-5.3-0t64 (5.3.128~dfsg-2.1+b1 Debian:13.7/stable [amd64])
Inst libsodium23 (1.0.18-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libzmq5 (4.3.5-1+b3 Debian:13.7/stable [amd64])
Inst libavformat61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libbs2b0 (3.1.0+dfsg-8+b1 Debian:13.7/stable [amd64])
Inst libflite1 (2.2-7 Debian:13.7/stable [amd64])
Inst libserd-0-0 (0.32.4-1 Debian:13.7/stable [amd64])
Inst libzix-0-0 (0.6.2-1 Debian:13.7/stable [amd64])
Inst libsord-0-0 (0.16.18-1 Debian:13.7/stable [amd64])
Inst libsratom-0-0 (0.6.18-1 Debian:13.7/stable [amd64])
Inst liblilv-0-0 (0.24.26-1 Debian:13.7/stable [amd64])
Inst libmysofa1 (1.3.3+dfsg-1 Debian:13.7/stable [amd64])
Inst libvulkan1 (1.4.309.0-1 Debian:13.7/stable [amd64])
Inst libplacebo349 (7.349.0-3 Debian:13.7/stable [amd64])
Inst libblas3 (3.12.1-6 Debian:13.7/stable [amd64])
Inst libgfortran5 (14.2.0-19 Debian:13.7/stable [amd64])
Inst liblapack3 (3.12.1-6 Debian:13.7/stable [amd64])
Inst libasyncns0 (0.8-6+b5 Debian:13.7/stable [amd64])
Inst libflac14 (1.5.0+ds-2 Debian:13.7/stable [amd64])
Inst libsndfile1 (1.2.2-2+deb13u1 Debian:13.7/stable [amd64])
Inst libpulse0 (17.0+dfsg1-2+b1 Debian:13.7/stable [amd64])
Inst libsphinxbase3t64 (0.8+5prealpha+1-21+b1 Debian:13.7/stable [amd64])
Inst libpocketsphinx3 (0.8+5prealpha+1-15+b4 Debian:13.7/stable [amd64])
Inst libpostproc58 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libfftw3-double3 (3.3.10-2+b1 Debian:13.7/stable [amd64])
Inst libsamplerate0 (0.2.2-4+b2 Debian:13.7/stable [amd64])
Inst librubberband2 (3.3.0+dfsg-2+b3 Debian:13.7/stable [amd64])
Inst libswscale8 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libvidstab1.1 (1.1.0-2+b2 Debian:13.7/stable [amd64])
Inst libzimg2 (3.0.5+ds1-1+b2 Debian:13.7/stable [amd64])
Inst libavfilter10 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libcaca0 (0.99.beta20-5+deb13u1 Debian:13.7/stable [amd64])
Inst libcdio19t64 (2.2.0-4.1~deb13u1 Debian:13.7/stable [amd64])
Inst libcdio-cdda2t64 (10.2+2.0.2-1+b1 Debian:13.7/stable [amd64])
Inst libcdio-paranoia2t64 (10.2+2.0.2-1+b1 Debian:13.7/stable [amd64])
Inst libdc1394-25 (2.2.6-5 Debian:13.7/stable [amd64])
Inst libglvnd0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libxcb-glx0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxcb-present0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxcb-xfixes0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxxf86vm1 (1:1.1.4-1+b4 Debian:13.7/stable [amd64])
Inst libdrm-amdgpu1 (2.4.124-2 Debian:13.7/stable [amd64])
Inst libpciaccess0 (0.17-3+b3 Debian:13.7/stable [amd64])
Inst libdrm-intel1 (2.4.124-2 Debian:13.7/stable [amd64])
Inst libz3-4 (4.13.3-1 Debian:13.7/stable [amd64])
Inst libllvm19 (1:19.1.7-3+b1 Debian:13.7/stable [amd64])
Inst libsensors-config (1:3.6.2-2 Debian:13.7/stable [all])
Inst libsensors5 (1:3.6.2-2 Debian:13.7/stable [amd64])
Inst libxcb-randr0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxcb-sync1 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxshmfence1 (1.3.3-1 Debian:13.7/stable [amd64])
Inst mesa-libgallium (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libwayland-server0 (1.23.1-3 Debian:13.7/stable [amd64])
Inst libgbm1 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libgl1-mesa-dri (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libglx-mesa0 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libglx0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgl1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libiec61883-0 (1.2.0-7 Debian:13.7/stable [amd64])
Inst libjack-jackd2-0 (1.9.22~dfsg-4 Debian:13.7/stable [amd64])
Inst libopenal-data (1:1.24.2-1 Debian:13.7/stable [all])
Inst libopenal1 (1:1.24.2-1 Debian:13.7/stable [amd64])
Inst libwayland-client0 (1.23.1-3 Debian:13.7/stable [amd64])
Inst libdecor-0-0 (0.2.2-2 Debian:13.7/stable [amd64])
Inst libwayland-cursor0 (1.23.1-3 Debian:13.7/stable [amd64])
Inst libwayland-egl1 (1.23.1-3 Debian:13.7/stable [amd64])
Inst libxcursor1 (1:1.2.3-1 Debian:13.7/stable [amd64])
Inst libxi6 (2:1.8.2-1 Debian:13.7/stable [amd64])
Inst libxkbcommon0 (1.7.0-2 Debian:13.7/stable [amd64])
Inst libxrandr2 (2:1.5.4-1+b3 Debian:13.7/stable [amd64])
Inst x11-common (1:7.7+24+deb13u1 Debian:13.7/stable [all])
Inst libxss1 (1:1.2.3-1+b3 Debian:13.7/stable [amd64])
Inst libsdl2-2.0-0 (2.32.4+dfsg-1 Debian:13.7/stable [amd64])
Inst libxcb-shape0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libxv1 (2:1.0.11-1.1+b3 Debian:13.7/stable [amd64])
Inst libavdevice61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst ffmpeg (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libcc1-0 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libitm1 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libasan8 (14.2.0-19 Debian:13.7/stable [amd64])
Inst liblsan0 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libtsan2 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libubsan1 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libhwasan0 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libquadmath0 (14.2.0-19 Debian:13.7/stable [amd64])
Inst libgcc-14-dev (14.2.0-19 Debian:13.7/stable [amd64])
Inst gcc-14-x86-64-linux-gnu (14.2.0-19 Debian:13.7/stable [amd64])
Inst gcc-14 (14.2.0-19 Debian:13.7/stable [amd64])
Inst gcc-x86-64-linux-gnu (4:14.2.0-1 Debian:13.7/stable [amd64])
Inst gcc (4:14.2.0-1 Debian:13.7/stable [amd64])
Inst golang-1.24-doc (1.24.4-1 Debian:13.7/stable [all])
Inst golang-1.24-src (1.24.4-1 Debian:13.7/stable [all])
Inst golang-1.24-go (1.24.4-1 Debian:13.7/stable [amd64])
Inst golang-1.24 (1.24.4-1 Debian:13.7/stable [all])
Inst golang-src (2:1.24~2 Debian:13.7/stable [all])
Inst golang-go (2:1.24~2 Debian:13.7/stable [amd64])
Inst golang-doc (2:1.24~2 Debian:13.7/stable [all])
Inst golang (2:1.24~2 Debian:13.7/stable [amd64])
Inst libc-dev-bin (2.41-12+deb13u4 Debian:13.7/stable [amd64])
Inst linux-libc-dev (6.12.107-1 Debian:13.7/stable, Debian-Security:13/stable-security [all])
Inst libcrypt-dev (1:4.4.38-1 Debian:13.7/stable [amd64])
Inst rpcsvc-proto (1.4.3-1 Debian:13.7/stable [amd64])
Inst libc6-dev (2.41-12+deb13u4 Debian:13.7/stable [amd64])
Inst libegl-mesa0 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libegl1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst xorg-sgml-doctools (1:1.11-1.1 Debian:13.7/stable [all])
Inst x11proto-dev (2024.1-1 Debian:13.7/stable [all])
Inst libxau-dev (1:1.0.11-1 Debian:13.7/stable [amd64])
Inst libxdmcp-dev (1:1.1.5-1 Debian:13.7/stable [amd64])
Inst xtrans-dev (1.4.0-1 Debian:13.7/stable [all])
Inst libxcb1-dev (1.17.0-2+b1 Debian:13.7/stable [amd64])
Inst libx11-dev (2:1.8.12-1 Debian:13.7/stable [amd64])
Inst libglx-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libegl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libfontenc1 (1:1.1.8-1+b2 Debian:13.7/stable [amd64])
Inst libglvnd-core-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgles1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgles2 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgles-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libopengl0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libopengl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libglvnd-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Inst libgl1-mesa-dev (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Inst libice6 (2:1.1.1-1 Debian:13.7/stable [amd64])
Inst libpkgconf3 (1.8.1-4 Debian:13.7/stable [amd64])
Inst libsm6 (2:1.2.6-1 Debian:13.7/stable [amd64])
Inst libunwind8 (1.8.1-0.1 Debian:13.7/stable [amd64])
Inst libv4lconvert0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Inst libv4l-0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Inst libv4l2rds0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Inst libxt6t64 (1:1.2.1-1.2+b2 Debian:13.7/stable [amd64])
Inst libxmu6 (2:1.1.3-3+b4 Debian:13.7/stable [amd64])
Inst libxpm4 (1:3.5.17-1+deb13u1 Debian:13.7/stable [amd64])
Inst libxaw7 (2:1.0.16-1 Debian:13.7/stable [amd64])
Inst libxrender-dev (1:0.9.12-1 Debian:13.7/stable [amd64])
Inst libxfixes-dev (1:6.0.0-2+b4 Debian:13.7/stable [amd64])
Inst libxcursor-dev (1:1.2.3-1 Debian:13.7/stable [amd64])
Inst libxext-dev (2:1.3.4-1+b3 Debian:13.7/stable [amd64])
Inst libxfont2 (1:2.0.6-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Inst libxi-dev (2:1.8.2-1 Debian:13.7/stable [amd64])
Inst libxinerama1 (2:1.1.4-3+b4 Debian:13.7/stable [amd64])
Inst libxinerama-dev (2:1.1.4-3+b4 Debian:13.7/stable [amd64])
Inst libxkbfile1 (1:1.1.0-1+b4 Debian:13.7/stable [amd64])
Inst libxrandr-dev (2:1.5.4-1+b3 Debian:13.7/stable [amd64])
Inst libxxf86vm-dev (1:1.1.4-1+b4 Debian:13.7/stable [amd64])
Inst pkgconf-bin (1.8.1-4 Debian:13.7/stable [amd64])
Inst pkgconf (1.8.1-4 Debian:13.7/stable [amd64])
Inst pkg-config (1.8.1-4 Debian:13.7/stable [amd64])
Inst v4l-utils (1.30.1-1 Debian:13.7/stable [amd64])
Inst x11-xkb-utils (7.7+9 Debian:13.7/stable [amd64])
Inst xserver-common (2:21.1.16-1.3+deb13u4 Debian-Security:13/stable-security [all])
Inst xvfb (2:21.1.16-1.3+deb13u4 Debian-Security:13/stable-security [amd64])
Conf libsframe1 (2.44-3 Debian:13.7/stable [amd64])
Conf binutils-common (2.44-3 Debian:13.7/stable [amd64])
Conf libbinutils (2.44-3 Debian:13.7/stable [amd64])
Conf libgprofng0 (2.44-3 Debian:13.7/stable [amd64])
Conf libctf-nobfd0 (2.44-3 Debian:13.7/stable [amd64])
Conf libctf0 (2.44-3 Debian:13.7/stable [amd64])
Conf binutils-x86-64-linux-gnu (2.44-3 Debian:13.7/stable [amd64])
Conf binutils (2.44-3 Debian:13.7/stable [amd64])
Conf libisl23 (0.27-1 Debian:13.7/stable [amd64])
Conf libmpfr6 (4.2.2-1 Debian:13.7/stable [amd64])
Conf libmpc3 (1.3.1-1+b3 Debian:13.7/stable [amd64])
Conf cpp-14-x86-64-linux-gnu (14.2.0-19 Debian:13.7/stable [amd64])
Conf cpp-14 (14.2.0-19 Debian:13.7/stable [amd64])
Conf cpp-x86-64-linux-gnu (4:14.2.0-1 Debian:13.7/stable [amd64])
Conf cpp (4:14.2.0-1 Debian:13.7/stable [amd64])
Conf libaom3 (3.12.1-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libdrm-common (2.4.124-2 Debian:13.7/stable [all])
Conf libdrm2 (2.4.124-2 Debian:13.7/stable [amd64])
Conf libva2 (2.22.0-3 Debian:13.7/stable [amd64])
Conf libva-drm2 (2.22.0-3 Debian:13.7/stable [amd64])
Conf libx11-xcb1 (2:1.8.12-1 Debian:13.7/stable [amd64])
Conf libxcb-dri3-0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxfixes3 (1:6.0.0-2+b4 Debian:13.7/stable [amd64])
Conf libva-x11-2 (2.22.0-3 Debian:13.7/stable [amd64])
Conf libvdpau1 (1.5-3+b1 Debian:13.7/stable [amd64])
Conf libvpl2 (1:2.14.0-1+b1 Debian:13.7/stable [amd64])
Conf ocl-icd-libopencl1 (2.3.3-1 Debian:13.7/stable [amd64])
Conf libavutil59 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf fonts-dejavu-mono (2.37-8 Debian:13.7/stable [all])
Conf fonts-dejavu-core (2.37-8 Debian:13.7/stable [all])
Conf fontconfig-config (2.15.0-2.3 Debian:13.7/stable [amd64])
Conf libfontconfig1 (2.15.0-2.3 Debian:13.7/stable [amd64])
Conf libpixman-1-0 (0.44.0-3 Debian:13.7/stable [amd64])
Conf libxcb-render0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxcb-shm0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxrender1 (1:0.9.12-1 Debian:13.7/stable [amd64])
Conf libcairo2 (1.18.4-1+b1 Debian:13.7/stable [amd64])
Conf libcodec2-1.2 (1.2.0-3 Debian:13.7/stable [amd64])
Conf libdav1d7 (1.5.1-1 Debian:13.7/stable [amd64])
Conf libgsm1 (1.0.22-1+b2 Debian:13.7/stable [amd64])
Conf libhwy1t64 (1.2.0-2+b2 Debian:13.7/stable [amd64])
Conf liblcms2-2 (2.16-2+deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libjxl0.11 (0.11.2-0.1~deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libmp3lame0 (3.100-6+b3 Debian:13.7/stable [amd64])
Conf libopenjp2-7 (2.5.3-2.1~deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libopus0 (1.5.2-2 Debian:13.7/stable [amd64])
Conf librav1e0.7 (0.7.1-9+b2 Debian:13.7/stable [amd64])
Conf libcairo-gobject2 (1.18.4-1+b1 Debian:13.7/stable [amd64])
Conf libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [all])
Conf libjpeg62-turbo (1:2.1.5-4 Debian:13.7/stable [amd64])
Conf libdeflate0 (1.23-2 Debian:13.7/stable [amd64])
Conf libjbig0 (2.1-6.1+b2 Debian:13.7/stable [amd64])
Conf liblerc4 (4.0.0+ds-5 Debian:13.7/stable [amd64])
Conf libsharpyuv0 (1.5.0-0.1 Debian:13.7/stable [amd64])
Conf libwebp7 (1.5.0-0.1 Debian:13.7/stable [amd64])
Conf libtiff6 (4.7.0-3+deb13u3 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libgdk-pixbuf-2.0-0 (2.42.12+dfsg-4+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf fontconfig (2.15.0-2.3 Debian:13.7/stable [amd64])
Conf libfribidi0 (1.0.16-1 Debian:13.7/stable [amd64])
Conf libgraphite2-3 (1.3.14-2+deb13u1 Debian:13.7/stable [amd64])
Conf libharfbuzz0b (10.2.0-1+deb13u1 Debian:13.7/stable [amd64])
Conf libthai-data (0.1.29-2 Debian:13.7/stable [all])
Conf libdatrie1 (0.2.13-3+b1 Debian:13.7/stable [amd64])
Conf libthai0 (0.1.29-2+b1 Debian:13.7/stable [amd64])
Conf libpango-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Conf libpangoft2-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Conf libpangocairo-1.0-0 (1.56.3-1 Debian:13.7/stable [amd64])
Conf librsvg2-2 (2.60.0+dfsg-1 Debian:13.7/stable [amd64])
Conf libshine3 (3.1.1-2+b2 Debian:13.7/stable [amd64])
Conf libsnappy1v5 (1.2.2-1 Debian:13.7/stable [amd64])
Conf libspeex1 (1.2.1-3 Debian:13.7/stable [amd64])
Conf libsvtav1enc2 (2.3.0+dfsg-1 Debian:13.7/stable [amd64])
Conf libgomp1 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libsoxr0 (0.1.3-4+b2 Debian:13.7/stable [amd64])
Conf libswresample5 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libtheoradec1 (1.2.0~alpha1+dfsg-6 Debian:13.7/stable [amd64])
Conf libogg0 (1.3.5-3+b2 Debian:13.7/stable [amd64])
Conf libtheoraenc1 (1.2.0~alpha1+dfsg-6 Debian:13.7/stable [amd64])
Conf libtwolame0 (0.4.0-2+b2 Debian:13.7/stable [amd64])
Conf libvorbis0a (1.3.7-3 Debian:13.7/stable [amd64])
Conf libvorbisenc2 (1.3.7-3 Debian:13.7/stable [amd64])
Conf libvpx9 (1.15.0-2.1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libwebpmux3 (1.5.0-0.1 Debian:13.7/stable [amd64])
Conf libx264-164 (2:0.164.3108+git31e19f9-2+b1 Debian:13.7/stable [amd64])
Conf libnuma1 (2.0.19-1 Debian:13.7/stable [amd64])
Conf libx265-215 (4.1-2 Debian:13.7/stable [amd64])
Conf libxvidcore4 (2:1.3.7-1+b2 Debian:13.7/stable [amd64])
Conf libzvbi-common (0.2.44-1 Debian:13.7/stable [all])
Conf libzvbi0t64 (0.2.44-1 Debian:13.7/stable [amd64])
Conf libavcodec61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libraw1394-11 (2.1.2-2+b2 Debian:13.7/stable [amd64])
Conf libavc1394-0 (0.5.4-5+b2 Debian:13.7/stable [amd64])
Conf libunibreak6 (6.1-3 Debian:13.7/stable [amd64])
Conf libass9 (1:0.17.3-1+deb13u1 Debian:13.7/stable [amd64])
Conf libudfread0 (1.1.2-1+b2 Debian:13.7/stable [amd64])
Conf libbluray2 (1:1.3.4-1+b2 Debian:13.7/stable [amd64])
Conf libchromaprint1 (1.5.1-7 Debian:13.7/stable [amd64])
Conf libdvdread8t64 (6.1.3-2 Debian:13.7/stable [amd64])
Conf libdvdnav4 (6.1.1-3+b1 Debian:13.7/stable [amd64])
Conf libgme0 (0.6.3-7+b2 Debian:13.7/stable [amd64])
Conf libmpg123-0t64 (1.32.10-1+deb13u1 Debian:13.7/stable [amd64])
Conf libvorbisfile3 (1.3.7-3 Debian:13.7/stable [amd64])
Conf libopenmpt0t64 (0.7.13-1+b1 Debian:13.7/stable [amd64])
Conf librabbitmq4 (0.15.0-1+deb13u2 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libcjson1 (1.7.18-3.1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libmbedcrypto16 (3.6.6-0.1~deb13u1 Debian:13.7/stable [amd64])
Conf librist4 (0.2.11+dfsg-1 Debian:13.7/stable [amd64])
Conf libsrt1.5-gnutls (1.5.4-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libssh-4 (0.11.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libnorm1t64 (1.5.9+dfsg-3.1+b2 Debian:13.7/stable [amd64])
Conf libpgm-5.3-0t64 (5.3.128~dfsg-2.1+b1 Debian:13.7/stable [amd64])
Conf libsodium23 (1.0.18-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libzmq5 (4.3.5-1+b3 Debian:13.7/stable [amd64])
Conf libavformat61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libbs2b0 (3.1.0+dfsg-8+b1 Debian:13.7/stable [amd64])
Conf libflite1 (2.2-7 Debian:13.7/stable [amd64])
Conf libserd-0-0 (0.32.4-1 Debian:13.7/stable [amd64])
Conf libzix-0-0 (0.6.2-1 Debian:13.7/stable [amd64])
Conf libsord-0-0 (0.16.18-1 Debian:13.7/stable [amd64])
Conf libsratom-0-0 (0.6.18-1 Debian:13.7/stable [amd64])
Conf liblilv-0-0 (0.24.26-1 Debian:13.7/stable [amd64])
Conf libmysofa1 (1.3.3+dfsg-1 Debian:13.7/stable [amd64])
Conf libvulkan1 (1.4.309.0-1 Debian:13.7/stable [amd64])
Conf libplacebo349 (7.349.0-3 Debian:13.7/stable [amd64])
Conf libblas3 (3.12.1-6 Debian:13.7/stable [amd64])
Conf libgfortran5 (14.2.0-19 Debian:13.7/stable [amd64])
Conf liblapack3 (3.12.1-6 Debian:13.7/stable [amd64])
Conf libasyncns0 (0.8-6+b5 Debian:13.7/stable [amd64])
Conf libflac14 (1.5.0+ds-2 Debian:13.7/stable [amd64])
Conf libsndfile1 (1.2.2-2+deb13u1 Debian:13.7/stable [amd64])
Conf libpulse0 (17.0+dfsg1-2+b1 Debian:13.7/stable [amd64])
Conf libsphinxbase3t64 (0.8+5prealpha+1-21+b1 Debian:13.7/stable [amd64])
Conf libpocketsphinx3 (0.8+5prealpha+1-15+b4 Debian:13.7/stable [amd64])
Conf libpostproc58 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libfftw3-double3 (3.3.10-2+b1 Debian:13.7/stable [amd64])
Conf libsamplerate0 (0.2.2-4+b2 Debian:13.7/stable [amd64])
Conf librubberband2 (3.3.0+dfsg-2+b3 Debian:13.7/stable [amd64])
Conf libswscale8 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libvidstab1.1 (1.1.0-2+b2 Debian:13.7/stable [amd64])
Conf libzimg2 (3.0.5+ds1-1+b2 Debian:13.7/stable [amd64])
Conf libavfilter10 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libcaca0 (0.99.beta20-5+deb13u1 Debian:13.7/stable [amd64])
Conf libcdio19t64 (2.2.0-4.1~deb13u1 Debian:13.7/stable [amd64])
Conf libcdio-cdda2t64 (10.2+2.0.2-1+b1 Debian:13.7/stable [amd64])
Conf libcdio-paranoia2t64 (10.2+2.0.2-1+b1 Debian:13.7/stable [amd64])
Conf libdc1394-25 (2.2.6-5 Debian:13.7/stable [amd64])
Conf libglvnd0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libxcb-glx0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxcb-present0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxcb-xfixes0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxxf86vm1 (1:1.1.4-1+b4 Debian:13.7/stable [amd64])
Conf libdrm-amdgpu1 (2.4.124-2 Debian:13.7/stable [amd64])
Conf libpciaccess0 (0.17-3+b3 Debian:13.7/stable [amd64])
Conf libdrm-intel1 (2.4.124-2 Debian:13.7/stable [amd64])
Conf libz3-4 (4.13.3-1 Debian:13.7/stable [amd64])
Conf libllvm19 (1:19.1.7-3+b1 Debian:13.7/stable [amd64])
Conf libsensors-config (1:3.6.2-2 Debian:13.7/stable [all])
Conf libsensors5 (1:3.6.2-2 Debian:13.7/stable [amd64])
Conf libxcb-randr0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxcb-sync1 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxshmfence1 (1.3.3-1 Debian:13.7/stable [amd64])
Conf mesa-libgallium (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libwayland-server0 (1.23.1-3 Debian:13.7/stable [amd64])
Conf libgbm1 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libgl1-mesa-dri (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libglx-mesa0 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libglx0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgl1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libiec61883-0 (1.2.0-7 Debian:13.7/stable [amd64])
Conf libjack-jackd2-0 (1.9.22~dfsg-4 Debian:13.7/stable [amd64])
Conf libopenal-data (1:1.24.2-1 Debian:13.7/stable [all])
Conf libopenal1 (1:1.24.2-1 Debian:13.7/stable [amd64])
Conf libwayland-client0 (1.23.1-3 Debian:13.7/stable [amd64])
Conf libdecor-0-0 (0.2.2-2 Debian:13.7/stable [amd64])
Conf libwayland-cursor0 (1.23.1-3 Debian:13.7/stable [amd64])
Conf libwayland-egl1 (1.23.1-3 Debian:13.7/stable [amd64])
Conf libxcursor1 (1:1.2.3-1 Debian:13.7/stable [amd64])
Conf libxi6 (2:1.8.2-1 Debian:13.7/stable [amd64])
Conf libxkbcommon0 (1.7.0-2 Debian:13.7/stable [amd64])
Conf libxrandr2 (2:1.5.4-1+b3 Debian:13.7/stable [amd64])
Conf x11-common (1:7.7+24+deb13u1 Debian:13.7/stable [all])
Conf libxss1 (1:1.2.3-1+b3 Debian:13.7/stable [amd64])
Conf libsdl2-2.0-0 (2.32.4+dfsg-1 Debian:13.7/stable [amd64])
Conf libxcb-shape0 (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libxv1 (2:1.0.11-1.1+b3 Debian:13.7/stable [amd64])
Conf libavdevice61 (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf ffmpeg (7:7.1.5-0+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libcc1-0 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libitm1 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libasan8 (14.2.0-19 Debian:13.7/stable [amd64])
Conf liblsan0 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libtsan2 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libubsan1 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libhwasan0 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libquadmath0 (14.2.0-19 Debian:13.7/stable [amd64])
Conf libgcc-14-dev (14.2.0-19 Debian:13.7/stable [amd64])
Conf gcc-14-x86-64-linux-gnu (14.2.0-19 Debian:13.7/stable [amd64])
Conf gcc-14 (14.2.0-19 Debian:13.7/stable [amd64])
Conf gcc-x86-64-linux-gnu (4:14.2.0-1 Debian:13.7/stable [amd64])
Conf gcc (4:14.2.0-1 Debian:13.7/stable [amd64])
Conf golang-1.24-doc (1.24.4-1 Debian:13.7/stable [all])
Conf golang-1.24-src (1.24.4-1 Debian:13.7/stable [all])
Conf golang-1.24-go (1.24.4-1 Debian:13.7/stable [amd64])
Conf golang-1.24 (1.24.4-1 Debian:13.7/stable [all])
Conf golang-src (2:1.24~2 Debian:13.7/stable [all])
Conf golang-go (2:1.24~2 Debian:13.7/stable [amd64])
Conf golang-doc (2:1.24~2 Debian:13.7/stable [all])
Conf golang (2:1.24~2 Debian:13.7/stable [amd64])
Conf libc-dev-bin (2.41-12+deb13u4 Debian:13.7/stable [amd64])
Conf linux-libc-dev (6.12.107-1 Debian:13.7/stable, Debian-Security:13/stable-security [all])
Conf libcrypt-dev (1:4.4.38-1 Debian:13.7/stable [amd64])
Conf rpcsvc-proto (1.4.3-1 Debian:13.7/stable [amd64])
Conf libc6-dev (2.41-12+deb13u4 Debian:13.7/stable [amd64])
Conf libegl-mesa0 (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libegl1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf xorg-sgml-doctools (1:1.11-1.1 Debian:13.7/stable [all])
Conf x11proto-dev (2024.1-1 Debian:13.7/stable [all])
Conf libxau-dev (1:1.0.11-1 Debian:13.7/stable [amd64])
Conf libxdmcp-dev (1:1.1.5-1 Debian:13.7/stable [amd64])
Conf xtrans-dev (1.4.0-1 Debian:13.7/stable [all])
Conf libxcb1-dev (1.17.0-2+b1 Debian:13.7/stable [amd64])
Conf libx11-dev (2:1.8.12-1 Debian:13.7/stable [amd64])
Conf libglx-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libegl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libfontenc1 (1:1.1.8-1+b2 Debian:13.7/stable [amd64])
Conf libglvnd-core-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgles1 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgles2 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgles-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libopengl0 (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libopengl-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libglvnd-dev (1.7.0-1+b2 Debian:13.7/stable [amd64])
Conf libgl1-mesa-dev (25.0.7-2+deb13u1 Debian:13.7/stable [amd64])
Conf libice6 (2:1.1.1-1 Debian:13.7/stable [amd64])
Conf libpkgconf3 (1.8.1-4 Debian:13.7/stable [amd64])
Conf libsm6 (2:1.2.6-1 Debian:13.7/stable [amd64])
Conf libunwind8 (1.8.1-0.1 Debian:13.7/stable [amd64])
Conf libv4lconvert0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Conf libv4l-0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Conf libv4l2rds0t64 (1.30.1-1 Debian:13.7/stable [amd64])
Conf libxt6t64 (1:1.2.1-1.2+b2 Debian:13.7/stable [amd64])
Conf libxmu6 (2:1.1.3-3+b4 Debian:13.7/stable [amd64])
Conf libxpm4 (1:3.5.17-1+deb13u1 Debian:13.7/stable [amd64])
Conf libxaw7 (2:1.0.16-1 Debian:13.7/stable [amd64])
Conf libxrender-dev (1:0.9.12-1 Debian:13.7/stable [amd64])
Conf libxfixes-dev (1:6.0.0-2+b4 Debian:13.7/stable [amd64])
Conf libxcursor-dev (1:1.2.3-1 Debian:13.7/stable [amd64])
Conf libxext-dev (2:1.3.4-1+b3 Debian:13.7/stable [amd64])
Conf libxfont2 (1:2.0.6-1+deb13u1 Debian:13.7/stable, Debian-Security:13/stable-security [amd64])
Conf libxi-dev (2:1.8.2-1 Debian:13.7/stable [amd64])
Conf libxinerama1 (2:1.1.4-3+b4 Debian:13.7/stable [amd64])
Conf libxinerama-dev (2:1.1.4-3+b4 Debian:13.7/stable [amd64])
Conf libxkbfile1 (1:1.1.0-1+b4 Debian:13.7/stable [amd64])
Conf libxrandr-dev (2:1.5.4-1+b3 Debian:13.7/stable [amd64])
Conf libxxf86vm-dev (1:1.1.4-1+b4 Debian:13.7/stable [amd64])
Conf pkgconf-bin (1.8.1-4 Debian:13.7/stable [amd64])
Conf pkgconf (1.8.1-4 Debian:13.7/stable [amd64])
Conf pkg-config (1.8.1-4 Debian:13.7/stable [amd64])
Conf v4l-utils (1.30.1-1 Debian:13.7/stable [amd64])
Conf x11-xkb-utils (7.7+9 Debian:13.7/stable [amd64])
Conf xserver-common (2:21.1.16-1.3+deb13u4 Debian-Security:13/stable-security [all])
Conf xvfb (2:21.1.16-1.3+deb13u4 Debian-Security:13/stable-security [amd64])
```

## Install output

```text
Reading package lists...
Building dependency tree...
Reading state information...
xauth is already the newest version (1:1.1.2-1.1).
xauth set to manually installed.
The following additional packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu fontconfig fontconfig-config
  fonts-dejavu-core fonts-dejavu-mono gcc-14 gcc-14-x86-64-linux-gnu
  gcc-x86-64-linux-gnu golang-1.24 golang-1.24-doc golang-1.24-go
  golang-1.24-src golang-doc golang-go golang-src libaom3 libasan8 libass9
  libasyncns0 libavc1394-0 libavcodec61 libavdevice61 libavfilter10
  libavformat61 libavutil59 libbinutils libblas3 libbluray2 libbs2b0
  libc-dev-bin libcaca0 libcairo-gobject2 libcairo2 libcc1-0 libcdio-cdda2t64
  libcdio-paranoia2t64 libcdio19t64 libchromaprint1 libcjson1 libcodec2-1.2
  libcrypt-dev libctf-nobfd0 libctf0 libdatrie1 libdav1d7 libdc1394-25
  libdecor-0-0 libdeflate0 libdrm-amdgpu1 libdrm-common libdrm-intel1 libdrm2
  libdvdnav4 libdvdread8t64 libegl-dev libegl-mesa0 libegl1 libfftw3-double3
  libflac14 libflite1 libfontconfig1 libfontenc1 libfribidi0 libgbm1
  libgcc-14-dev libgdk-pixbuf-2.0-0 libgdk-pixbuf2.0-common libgfortran5
  libgl-dev libgl1 libgles-dev libgles1 libgles2 libglvnd-core-dev
  libglvnd-dev libglvnd0 libglx-dev libglx-mesa0 libglx0 libgme0 libgomp1
  libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0 libhwy1t64
  libice6 libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0
  libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0
  libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6
  libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0 libopenal-data
  libopenal1 libopengl-dev libopengl0 libopenjp2-7 libopenmpt0t64 libopus0
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0
  libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3
  libpostproc58 libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11
  librist4 librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0
  libsensors-config libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3
  libsm6 libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-xcb1 libx264-164 libx265-215
  libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0 libxcb-randr0
  libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1 libxcb-xfixes0
  libxcb1-dev libxcursor1 libxdmcp-dev libxext-dev libxfixes-dev libxfixes3
  libxfont2 libxi6 libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1 libxt6t64 libxv1
  libxvidcore4 libxxf86vm1 libz3-4 libzimg2 libzix-0-0 libzmq5 libzvbi-common
  libzvbi0t64 linux-libc-dev mesa-libgallium ocl-icd-libopencl1 pkgconf
  pkgconf-bin rpcsvc-proto x11-common x11-xkb-utils x11proto-dev
  xorg-sgml-doctools xserver-common xtrans-dev
Suggested packages:
  binutils-doc gprofng-gui binutils-gold cpp-doc gcc-14-locales cpp-14-doc
  ffmpeg-doc gcc-multilib make manpages-dev autoconf automake libtool flex
  bison gdb gcc-doc gcc-14-multilib gcc-14-doc gdb-x86-64-linux-gnu bzr | brz
  mercurial subversion libcuda1 libnvcuvid1 libnvidia-encode1 libbluray-bdj
  libc-devtools glibc-doc libdvdcss2 libfftw3-bin libfftw3-dev jackd2
  liblcms2-utils libportaudio2 libsndio7.0 opus-tools pulseaudio
  libraw1394-doc librsvg2-bin xdg-utils lm-sensors serdi sordi speex
  libx11-doc libxcb-doc libxext-doc opencl-icd
Recommended packages:
  g++ libaacs0 manpages-dev default-libdecor-0-plugin-1 | libdecor-0-plugin-1
  libgdk-pixbuf2.0-bin pocketsphinx-en-us librsvg2-common va-driver-all
  | va-driver vdpau-driver-all | vdpau-driver mesa-vulkan-drivers | vulkan-icd
  xfonts-base
The following NEW packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu ffmpeg fontconfig
  fontconfig-config fonts-dejavu-core fonts-dejavu-mono gcc gcc-14
  gcc-14-x86-64-linux-gnu gcc-x86-64-linux-gnu golang golang-1.24
  golang-1.24-doc golang-1.24-go golang-1.24-src golang-doc golang-go
  golang-src libaom3 libasan8 libass9 libasyncns0 libavc1394-0 libavcodec61
  libavdevice61 libavfilter10 libavformat61 libavutil59 libbinutils libblas3
  libbluray2 libbs2b0 libc-dev-bin libc6-dev libcaca0 libcairo-gobject2
  libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64 libcdio19t64
  libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev libctf-nobfd0 libctf0
  libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0 libdeflate0 libdrm-amdgpu1
  libdrm-common libdrm-intel1 libdrm2 libdvdnav4 libdvdread8t64 libegl-dev
  libegl-mesa0 libegl1 libfftw3-double3 libflac14 libflite1 libfontconfig1
  libfontenc1 libfribidi0 libgbm1 libgcc-14-dev libgdk-pixbuf-2.0-0
  libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1 libgl1-mesa-dev
  libgl1-mesa-dri libgles-dev libgles1 libgles2 libglvnd-core-dev libglvnd-dev
  libglvnd0 libglx-dev libglx-mesa0 libglx0 libgme0 libgomp1 libgprofng0
  libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0 libhwy1t64 libice6
  libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0 libjpeg62-turbo
  libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0 libllvm19 liblsan0
  libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6 libmpg123-0t64 libmysofa1
  libnorm1t64 libnuma1 libogg0 libopenal-data libopenal1 libopengl-dev
  libopengl0 libopenjp2-7 libopenmpt0t64 libopus0 libpango-1.0-0
  libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0 libpgm-5.3-0t64
  libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3 libpostproc58
  libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11 librist4
  librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0 libsensors-config
  libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3 libsm6
  libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-dev libx11-xcb1 libx264-164
  libx265-215 libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0
  libxcb-randr0 libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1
  libxcb-xfixes0 libxcb1-dev libxcursor-dev libxcursor1 libxdmcp-dev
  libxext-dev libxfixes-dev libxfixes3 libxfont2 libxi-dev libxi6
  libxinerama-dev libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr-dev libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1
  libxt6t64 libxv1 libxvidcore4 libxxf86vm-dev libxxf86vm1 libz3-4 libzimg2
  libzix-0-0 libzmq5 libzvbi-common libzvbi0t64 linux-libc-dev mesa-libgallium
  ocl-icd-libopencl1 pkg-config pkgconf pkgconf-bin rpcsvc-proto v4l-utils
  x11-common x11-xkb-utils x11proto-dev xorg-sgml-doctools xserver-common
  xtrans-dev xvfb
0 upgraded, 263 newly installed, 0 to remove and 0 not upgraded.
Need to get 240 MB of archives.
After this operation, 925 MB of additional disk space will be used.
Get:1 http://deb.debian.org/debian trixie/main amd64 libsframe1 amd64 2.44-3 [78.4 kB]
Get:2 http://security.debian.org/debian-security trixie-security/main amd64 xserver-common all 2:21.1.16-1.3+deb13u4 [2410 kB]
Get:3 http://deb.debian.org/debian trixie/main amd64 binutils-common amd64 2.44-3 [2509 kB]
Get:4 http://security.debian.org/debian-security trixie-security/main amd64 xvfb amd64 2:21.1.16-1.3+deb13u4 [3199 kB]
Get:5 http://deb.debian.org/debian trixie/main amd64 libbinutils amd64 2.44-3 [534 kB]
Get:6 http://deb.debian.org/debian trixie/main amd64 libgprofng0 amd64 2.44-3 [808 kB]
Get:7 http://deb.debian.org/debian trixie/main amd64 libctf-nobfd0 amd64 2.44-3 [156 kB]
Get:8 http://deb.debian.org/debian trixie/main amd64 libctf0 amd64 2.44-3 [88.6 kB]
Get:9 http://deb.debian.org/debian trixie/main amd64 binutils-x86-64-linux-gnu amd64 2.44-3 [1014 kB]
Get:10 http://deb.debian.org/debian trixie/main amd64 binutils amd64 2.44-3 [265 kB]
Get:11 http://deb.debian.org/debian trixie/main amd64 libisl23 amd64 0.27-1 [659 kB]
Get:12 http://deb.debian.org/debian trixie/main amd64 libmpfr6 amd64 4.2.2-1 [729 kB]
Get:13 http://deb.debian.org/debian trixie/main amd64 libmpc3 amd64 1.3.1-1+b3 [52.2 kB]
Get:14 http://deb.debian.org/debian trixie/main amd64 cpp-14-x86-64-linux-gnu amd64 14.2.0-19 [11.0 MB]
Get:15 http://deb.debian.org/debian trixie/main amd64 cpp-14 amd64 14.2.0-19 [1280 B]
Get:16 http://deb.debian.org/debian trixie/main amd64 cpp-x86-64-linux-gnu amd64 4:14.2.0-1 [4840 B]
Get:17 http://deb.debian.org/debian trixie/main amd64 cpp amd64 4:14.2.0-1 [1568 B]
Get:18 http://deb.debian.org/debian trixie/main amd64 libaom3 amd64 3.12.1-1+deb13u1 [1872 kB]
Get:19 http://deb.debian.org/debian trixie/main amd64 libdrm-common all 2.4.124-2 [8288 B]
Get:20 http://deb.debian.org/debian trixie/main amd64 libdrm2 amd64 2.4.124-2 [39.0 kB]
Get:21 http://deb.debian.org/debian trixie/main amd64 libva2 amd64 2.22.0-3 [79.4 kB]
Get:22 http://deb.debian.org/debian trixie/main amd64 libva-drm2 amd64 2.22.0-3 [18.3 kB]
Get:23 http://deb.debian.org/debian trixie/main amd64 libx11-xcb1 amd64 2:1.8.12-1 [247 kB]
Get:24 http://deb.debian.org/debian trixie/main amd64 libxcb-dri3-0 amd64 1.17.0-2+b1 [107 kB]
Get:25 http://deb.debian.org/debian trixie/main amd64 libxfixes3 amd64 1:6.0.0-2+b4 [20.2 kB]
Get:26 http://deb.debian.org/debian trixie/main amd64 libva-x11-2 amd64 2.22.0-3 [23.1 kB]
Get:27 http://deb.debian.org/debian trixie/main amd64 libvdpau1 amd64 1.5-3+b1 [27.2 kB]
Get:28 http://deb.debian.org/debian trixie/main amd64 libvpl2 amd64 1:2.14.0-1+b1 [129 kB]
Get:29 http://deb.debian.org/debian trixie/main amd64 ocl-icd-libopencl1 amd64 2.3.3-1 [42.9 kB]
Get:30 http://deb.debian.org/debian trixie/main amd64 libavutil59 amd64 7:7.1.5-0+deb13u1 [425 kB]
Get:31 http://deb.debian.org/debian trixie/main amd64 fonts-dejavu-mono all 2.37-8 [489 kB]
Get:32 http://deb.debian.org/debian trixie/main amd64 fonts-dejavu-core all 2.37-8 [840 kB]
Get:33 http://deb.debian.org/debian trixie/main amd64 fontconfig-config amd64 2.15.0-2.3 [318 kB]
Get:34 http://deb.debian.org/debian trixie/main amd64 libfontconfig1 amd64 2.15.0-2.3 [392 kB]
Get:35 http://deb.debian.org/debian trixie/main amd64 libpixman-1-0 amd64 0.44.0-3 [248 kB]
Get:36 http://deb.debian.org/debian trixie/main amd64 libxcb-render0 amd64 1.17.0-2+b1 [115 kB]
Get:37 http://deb.debian.org/debian trixie/main amd64 libxcb-shm0 amd64 1.17.0-2+b1 [105 kB]
Get:38 http://deb.debian.org/debian trixie/main amd64 libxrender1 amd64 1:0.9.12-1 [27.9 kB]
Get:39 http://deb.debian.org/debian trixie/main amd64 libcairo2 amd64 1.18.4-1+b1 [538 kB]
Get:40 http://deb.debian.org/debian trixie/main amd64 libcodec2-1.2 amd64 1.2.0-3 [8170 kB]
Get:41 http://deb.debian.org/debian trixie/main amd64 libdav1d7 amd64 1.5.1-1 [559 kB]
Get:42 http://deb.debian.org/debian trixie/main amd64 libgsm1 amd64 1.0.22-1+b2 [29.3 kB]
Get:43 http://deb.debian.org/debian trixie/main amd64 libhwy1t64 amd64 1.2.0-2+b2 [676 kB]
Get:44 http://deb.debian.org/debian trixie/main amd64 liblcms2-2 amd64 2.16-2+deb13u2 [160 kB]
Ign:45 http://deb.debian.org/debian trixie/main amd64 libjxl0.11 amd64 0.11.2-0.1~deb13u2
Get:46 http://deb.debian.org/debian trixie/main amd64 libmp3lame0 amd64 3.100-6+b3 [363 kB]
Err:45 http://deb.debian.org/debian trixie/main amd64 libjxl0.11 amd64 0.11.2-0.1~deb13u2
  404  Not Found [IP: 151.101.66.132 80]
  404  Not Found [IP: 151.101.2.132 80]
Get:47 http://deb.debian.org/debian trixie/main amd64 libopenjp2-7 amd64 2.5.3-2.1~deb13u2 [205 kB]
Get:48 http://deb.debian.org/debian trixie/main amd64 libopus0 amd64 1.5.2-2 [2852 kB]
Get:49 http://deb.debian.org/debian trixie/main amd64 librav1e0.7 amd64 0.7.1-9+b2 [946 kB]
Get:50 http://deb.debian.org/debian trixie/main amd64 libcairo-gobject2 amd64 1.18.4-1+b1 [130 kB]
Get:51 http://deb.debian.org/debian trixie/main amd64 libgdk-pixbuf2.0-common all 2.42.12+dfsg-4+deb13u1 [312 kB]
Get:52 http://deb.debian.org/debian trixie/main amd64 libjpeg62-turbo amd64 1:2.1.5-4 [168 kB]
Get:53 http://deb.debian.org/debian trixie/main amd64 libdeflate0 amd64 1.23-2 [47.3 kB]
Get:54 http://deb.debian.org/debian trixie/main amd64 libjbig0 amd64 2.1-6.1+b2 [32.1 kB]
Get:55 http://deb.debian.org/debian trixie/main amd64 liblerc4 amd64 4.0.0+ds-5 [183 kB]
Get:56 http://deb.debian.org/debian trixie/main amd64 libsharpyuv0 amd64 1.5.0-0.1 [116 kB]
Get:57 http://deb.debian.org/debian trixie/main amd64 libwebp7 amd64 1.5.0-0.1 [318 kB]
Get:58 http://deb.debian.org/debian trixie/main amd64 libtiff6 amd64 4.7.0-3+deb13u3 [345 kB]
Get:59 http://deb.debian.org/debian trixie/main amd64 libgdk-pixbuf-2.0-0 amd64 2.42.12+dfsg-4+deb13u1 [141 kB]
Get:60 http://deb.debian.org/debian trixie/main amd64 fontconfig amd64 2.15.0-2.3 [463 kB]
Get:61 http://deb.debian.org/debian trixie/main amd64 libfribidi0 amd64 1.0.16-1 [26.5 kB]
Get:62 http://deb.debian.org/debian trixie/main amd64 libgraphite2-3 amd64 1.3.14-2+deb13u1 [75.2 kB]
Get:63 http://deb.debian.org/debian trixie/main amd64 libharfbuzz0b amd64 10.2.0-1+deb13u1 [479 kB]
Get:64 http://deb.debian.org/debian trixie/main amd64 libthai-data all 0.1.29-2 [168 kB]
Get:65 http://deb.debian.org/debian trixie/main amd64 libdatrie1 amd64 0.2.13-3+b1 [38.1 kB]
Get:66 http://deb.debian.org/debian trixie/main amd64 libthai0 amd64 0.1.29-2+b1 [49.4 kB]
Get:67 http://deb.debian.org/debian trixie/main amd64 libpango-1.0-0 amd64 1.56.3-1 [226 kB]
Get:68 http://deb.debian.org/debian trixie/main amd64 libpangoft2-1.0-0 amd64 1.56.3-1 [55.6 kB]
Get:69 http://deb.debian.org/debian trixie/main amd64 libpangocairo-1.0-0 amd64 1.56.3-1 [35.7 kB]
Err:70 http://deb.debian.org/debian trixie/main amd64 librsvg2-2 amd64 2.60.0+dfsg-1
  404  Not Found [IP: 151.101.66.132 80]
Get:71 http://deb.debian.org/debian trixie/main amd64 libshine3 amd64 3.1.1-2+b2 [23.1 kB]
Get:72 http://deb.debian.org/debian trixie/main amd64 libsnappy1v5 amd64 1.2.2-1 [29.3 kB]
Get:73 http://deb.debian.org/debian trixie/main amd64 libspeex1 amd64 1.2.1-3 [56.8 kB]
Get:74 http://deb.debian.org/debian trixie/main amd64 libsvtav1enc2 amd64 2.3.0+dfsg-1 [2489 kB]
Get:75 http://deb.debian.org/debian trixie/main amd64 libgomp1 amd64 14.2.0-19 [137 kB]
Get:76 http://deb.debian.org/debian trixie/main amd64 libsoxr0 amd64 0.1.3-4+b2 [81.0 kB]
Get:77 http://deb.debian.org/debian trixie/main amd64 libswresample5 amd64 7:7.1.5-0+deb13u1 [109 kB]
Get:78 http://deb.debian.org/debian trixie/main amd64 libtheoradec1 amd64 1.2.0~alpha1+dfsg-6 [58.4 kB]
Get:79 http://deb.debian.org/debian trixie/main amd64 libogg0 amd64 1.3.5-3+b2 [23.8 kB]
Get:80 http://deb.debian.org/debian trixie/main amd64 libtheoraenc1 amd64 1.2.0~alpha1+dfsg-6 [108 kB]
Get:81 http://deb.debian.org/debian trixie/main amd64 libtwolame0 amd64 0.4.0-2+b2 [51.3 kB]
Get:82 http://deb.debian.org/debian trixie/main amd64 libvorbis0a amd64 1.3.7-3 [90.0 kB]
Get:83 http://deb.debian.org/debian trixie/main amd64 libvorbisenc2 amd64 1.3.7-3 [75.4 kB]
Get:84 http://deb.debian.org/debian trixie/main amd64 libvpx9 amd64 1.15.0-2.1+deb13u1 [1115 kB]
Get:85 http://deb.debian.org/debian trixie/main amd64 libwebpmux3 amd64 1.5.0-0.1 [126 kB]
Get:86 http://deb.debian.org/debian trixie/main amd64 libx264-164 amd64 2:0.164.3108+git31e19f9-2+b1 [558 kB]
Get:87 http://deb.debian.org/debian trixie/main amd64 libnuma1 amd64 2.0.19-1 [22.2 kB]
Get:88 http://deb.debian.org/debian trixie/main amd64 libx265-215 amd64 4.1-2 [1237 kB]
Get:89 http://deb.debian.org/debian trixie/main amd64 libxvidcore4 amd64 2:1.3.7-1+b2 [252 kB]
Get:90 http://deb.debian.org/debian trixie/main amd64 libzvbi-common all 0.2.44-1 [71.4 kB]
Get:91 http://deb.debian.org/debian trixie/main amd64 libzvbi0t64 amd64 0.2.44-1 [278 kB]
Get:92 http://deb.debian.org/debian trixie/main amd64 libavcodec61 amd64 7:7.1.5-0+deb13u1 [5821 kB]
Get:93 http://deb.debian.org/debian trixie/main amd64 libraw1394-11 amd64 2.1.2-2+b2 [38.8 kB]
Get:94 http://deb.debian.org/debian trixie/main amd64 libavc1394-0 amd64 0.5.4-5+b2 [18.2 kB]
Get:95 http://deb.debian.org/debian trixie/main amd64 libunibreak6 amd64 6.1-3 [21.9 kB]
Get:96 http://deb.debian.org/debian trixie/main amd64 libass9 amd64 1:0.17.3-1+deb13u1 [114 kB]
Get:97 http://deb.debian.org/debian trixie/main amd64 libudfread0 amd64 1.1.2-1+b2 [17.7 kB]
Get:98 http://deb.debian.org/debian trixie/main amd64 libbluray2 amd64 1:1.3.4-1+b2 [138 kB]
Get:99 http://deb.debian.org/debian trixie/main amd64 libchromaprint1 amd64 1.5.1-7 [42.9 kB]
Get:100 http://deb.debian.org/debian trixie/main amd64 libdvdread8t64 amd64 6.1.3-2 [86.2 kB]
Get:101 http://deb.debian.org/debian trixie/main amd64 libdvdnav4 amd64 6.1.1-3+b1 [44.5 kB]
Get:102 http://deb.debian.org/debian trixie/main amd64 libgme0 amd64 0.6.3-7+b2 [131 kB]
Get:103 http://deb.debian.org/debian trixie/main amd64 libmpg123-0t64 amd64 1.32.10-1+deb13u1 [149 kB]
Get:104 http://deb.debian.org/debian trixie/main amd64 libvorbisfile3 amd64 1.3.7-3 [20.9 kB]
Get:105 http://deb.debian.org/debian trixie/main amd64 libopenmpt0t64 amd64 0.7.13-1+b1 [855 kB]
Get:106 http://deb.debian.org/debian trixie/main amd64 librabbitmq4 amd64 0.15.0-1+deb13u2 [42.5 kB]
Get:107 http://deb.debian.org/debian trixie/main amd64 libcjson1 amd64 1.7.18-3.1+deb13u1 [29.8 kB]
Get:108 http://deb.debian.org/debian trixie/main amd64 libmbedcrypto16 amd64 3.6.6-0.1~deb13u1 [365 kB]
Get:109 http://deb.debian.org/debian trixie/main amd64 librist4 amd64 0.2.11+dfsg-1 [72.1 kB]
Get:110 http://deb.debian.org/debian trixie/main amd64 libsrt1.5-gnutls amd64 1.5.4-1+deb13u1 [348 kB]
Get:111 http://deb.debian.org/debian trixie/main amd64 libssh-4 amd64 0.11.5-0+deb13u1 [212 kB]
Get:112 http://deb.debian.org/debian trixie/main amd64 libnorm1t64 amd64 1.5.9+dfsg-3.1+b2 [221 kB]
Get:113 http://deb.debian.org/debian trixie/main amd64 libpgm-5.3-0t64 amd64 5.3.128~dfsg-2.1+b1 [162 kB]
Get:114 http://deb.debian.org/debian trixie/main amd64 libsodium23 amd64 1.0.18-1+deb13u1 [165 kB]
Get:115 http://deb.debian.org/debian trixie/main amd64 libzmq5 amd64 4.3.5-1+b3 [283 kB]
Get:116 http://deb.debian.org/debian trixie/main amd64 libavformat61 amd64 7:7.1.5-0+deb13u1 [1203 kB]
Get:117 http://deb.debian.org/debian trixie/main amd64 libbs2b0 amd64 3.1.0+dfsg-8+b1 [12.5 kB]
Get:118 http://deb.debian.org/debian trixie/main amd64 libflite1 amd64 2.2-7 [12.8 MB]
Get:119 http://deb.debian.org/debian trixie/main amd64 libserd-0-0 amd64 0.32.4-1 [47.0 kB]
Get:120 http://deb.debian.org/debian trixie/main amd64 libzix-0-0 amd64 0.6.2-1 [23.1 kB]
Get:121 http://deb.debian.org/debian trixie/main amd64 libsord-0-0 amd64 0.16.18-1 [18.0 kB]
Get:122 http://deb.debian.org/debian trixie/main amd64 libsratom-0-0 amd64 0.6.18-1 [17.7 kB]
Get:123 http://deb.debian.org/debian trixie/main amd64 liblilv-0-0 amd64 0.24.26-1 [43.5 kB]
Get:124 http://deb.debian.org/debian trixie/main amd64 libmysofa1 amd64 1.3.3+dfsg-1 [1158 kB]
Get:125 http://deb.debian.org/debian trixie/main amd64 libvulkan1 amd64 1.4.309.0-1 [130 kB]
Get:126 http://deb.debian.org/debian trixie/main amd64 libplacebo349 amd64 7.349.0-3 [2542 kB]
Get:127 http://deb.debian.org/debian trixie/main amd64 libblas3 amd64 3.12.1-6 [160 kB]
Get:128 http://deb.debian.org/debian trixie/main amd64 libgfortran5 amd64 14.2.0-19 [836 kB]
Get:129 http://deb.debian.org/debian trixie/main amd64 liblapack3 amd64 3.12.1-6 [2447 kB]
Get:130 http://deb.debian.org/debian trixie/main amd64 libasyncns0 amd64 0.8-6+b5 [12.0 kB]
Get:131 http://deb.debian.org/debian trixie/main amd64 libflac14 amd64 1.5.0+ds-2 [210 kB]
Get:132 http://deb.debian.org/debian trixie/main amd64 libsndfile1 amd64 1.2.2-2+deb13u1 [199 kB]
Get:133 http://deb.debian.org/debian trixie/main amd64 libpulse0 amd64 17.0+dfsg1-2+b1 [276 kB]
Get:134 http://deb.debian.org/debian trixie/main amd64 libsphinxbase3t64 amd64 0.8+5prealpha+1-21+b1 [121 kB]
Get:135 http://deb.debian.org/debian trixie/main amd64 libpocketsphinx3 amd64 0.8+5prealpha+1-15+b4 [126 kB]
Get:136 http://deb.debian.org/debian trixie/main amd64 libpostproc58 amd64 7:7.1.5-0+deb13u1 [96.0 kB]
Get:137 http://deb.debian.org/debian trixie/main amd64 libfftw3-double3 amd64 3.3.10-2+b1 [781 kB]
Get:138 http://deb.debian.org/debian trixie/main amd64 libsamplerate0 amd64 0.2.2-4+b2 [950 kB]
Get:139 http://deb.debian.org/debian trixie/main amd64 librubberband2 amd64 3.3.0+dfsg-2+b3 [142 kB]
Get:140 http://deb.debian.org/debian trixie/main amd64 libswscale8 amd64 7:7.1.5-0+deb13u1 [242 kB]
Get:141 http://deb.debian.org/debian trixie/main amd64 libvidstab1.1 amd64 1.1.0-2+b2 [38.9 kB]
Get:142 http://deb.debian.org/debian trixie/main amd64 libzimg2 amd64 3.0.5+ds1-1+b2 [244 kB]
Get:143 http://deb.debian.org/debian trixie/main amd64 libavfilter10 amd64 7:7.1.5-0+deb13u1 [4121 kB]
Get:144 http://deb.debian.org/debian trixie/main amd64 libcaca0 amd64 0.99.beta20-5+deb13u1 [202 kB]
Get:145 http://deb.debian.org/debian trixie/main amd64 libcdio19t64 amd64 2.2.0-4.1~deb13u1 [61.6 kB]
Get:146 http://deb.debian.org/debian trixie/main amd64 libcdio-cdda2t64 amd64 10.2+2.0.2-1+b1 [17.7 kB]
Get:147 http://deb.debian.org/debian trixie/main amd64 libcdio-paranoia2t64 amd64 10.2+2.0.2-1+b1 [17.4 kB]
Get:148 http://deb.debian.org/debian trixie/main amd64 libdc1394-25 amd64 2.2.6-5 [111 kB]
Get:149 http://deb.debian.org/debian trixie/main amd64 libglvnd0 amd64 1.7.0-1+b2 [52.0 kB]
Get:150 http://deb.debian.org/debian trixie/main amd64 libxcb-glx0 amd64 1.17.0-2+b1 [122 kB]
Get:151 http://deb.debian.org/debian trixie/main amd64 libxcb-present0 amd64 1.17.0-2+b1 [106 kB]
Get:152 http://deb.debian.org/debian trixie/main amd64 libxcb-xfixes0 amd64 1.17.0-2+b1 [109 kB]
Get:153 http://deb.debian.org/debian trixie/main amd64 libxxf86vm1 amd64 1:1.1.4-1+b4 [19.3 kB]
Get:154 http://deb.debian.org/debian trixie/main amd64 libdrm-amdgpu1 amd64 2.4.124-2 [22.6 kB]
Get:155 http://deb.debian.org/debian trixie/main amd64 libpciaccess0 amd64 0.17-3+b3 [51.9 kB]
Get:156 http://deb.debian.org/debian trixie/main amd64 libdrm-intel1 amd64 2.4.124-2 [64.1 kB]
Get:157 http://deb.debian.org/debian trixie/main amd64 libz3-4 amd64 4.13.3-1 [8560 kB]
Get:158 http://deb.debian.org/debian trixie/main amd64 libllvm19 amd64 1:19.1.7-3+b1 [26.0 MB]
Get:159 http://deb.debian.org/debian trixie/main amd64 libsensors-config all 1:3.6.2-2 [16.2 kB]
Get:160 http://deb.debian.org/debian trixie/main amd64 libsensors5 amd64 1:3.6.2-2 [37.5 kB]
Get:161 http://deb.debian.org/debian trixie/main amd64 libxcb-randr0 amd64 1.17.0-2+b1 [117 kB]
Get:162 http://deb.debian.org/debian trixie/main amd64 libxcb-sync1 amd64 1.17.0-2+b1 [109 kB]
Get:163 http://deb.debian.org/debian trixie/main amd64 libxshmfence1 amd64 1.3.3-1 [10.9 kB]
Get:164 http://deb.debian.org/debian trixie/main amd64 mesa-libgallium amd64 25.0.7-2+deb13u1 [9630 kB]
Get:165 http://deb.debian.org/debian trixie/main amd64 libwayland-server0 amd64 1.23.1-3 [34.4 kB]
Get:166 http://deb.debian.org/debian trixie/main amd64 libgbm1 amd64 25.0.7-2+deb13u1 [44.6 kB]
Get:167 http://deb.debian.org/debian trixie/main amd64 libgl1-mesa-dri amd64 25.0.7-2+deb13u1 [46.2 kB]
Get:168 http://deb.debian.org/debian trixie/main amd64 libglx-mesa0 amd64 25.0.7-2+deb13u1 [143 kB]
Get:169 http://deb.debian.org/debian trixie/main amd64 libglx0 amd64 1.7.0-1+b2 [34.9 kB]
Get:170 http://deb.debian.org/debian trixie/main amd64 libgl1 amd64 1.7.0-1+b2 [89.5 kB]
Get:171 http://deb.debian.org/debian trixie/main amd64 libiec61883-0 amd64 1.2.0-7 [30.6 kB]
Get:172 http://deb.debian.org/debian trixie/main amd64 libjack-jackd2-0 amd64 1.9.22~dfsg-4 [287 kB]
Get:173 http://deb.debian.org/debian trixie/main amd64 libopenal-data all 1:1.24.2-1 [168 kB]
Get:174 http://deb.debian.org/debian trixie/main amd64 libopenal1 amd64 1:1.24.2-1 [637 kB]
Get:175 http://deb.debian.org/debian trixie/main amd64 libwayland-client0 amd64 1.23.1-3 [26.8 kB]
Get:176 http://deb.debian.org/debian trixie/main amd64 libdecor-0-0 amd64 0.2.2-2 [15.5 kB]
Get:177 http://deb.debian.org/debian trixie/main amd64 libwayland-cursor0 amd64 1.23.1-3 [11.9 kB]
Get:178 http://deb.debian.org/debian trixie/main amd64 libwayland-egl1 amd64 1.23.1-3 [5860 B]
Get:179 http://deb.debian.org/debian trixie/main amd64 libxcursor1 amd64 1:1.2.3-1 [39.7 kB]
Get:180 http://deb.debian.org/debian trixie/main amd64 libxi6 amd64 2:1.8.2-1 [78.9 kB]
Get:181 http://deb.debian.org/debian trixie/main amd64 libxkbcommon0 amd64 1.7.0-2 [113 kB]
Get:182 http://deb.debian.org/debian trixie/main amd64 libxrandr2 amd64 2:1.5.4-1+b3 [36.3 kB]
Get:183 http://deb.debian.org/debian trixie/main amd64 x11-common all 1:7.7+24+deb13u1 [217 kB]
Get:184 http://deb.debian.org/debian trixie/main amd64 libxss1 amd64 1:1.2.3-1+b3 [17.0 kB]
Get:185 http://deb.debian.org/debian trixie/main amd64 libsdl2-2.0-0 amd64 2.32.4+dfsg-1 [669 kB]
Get:186 http://deb.debian.org/debian trixie/main amd64 libxcb-shape0 amd64 1.17.0-2+b1 [106 kB]
Get:187 http://deb.debian.org/debian trixie/main amd64 libxv1 amd64 2:1.0.11-1.1+b3 [23.4 kB]
Get:188 http://deb.debian.org/debian trixie/main amd64 libavdevice61 amd64 7:7.1.5-0+deb13u1 [127 kB]
Get:189 http://deb.debian.org/debian trixie/main amd64 ffmpeg amd64 7:7.1.5-0+deb13u1 [2002 kB]
Get:190 http://deb.debian.org/debian trixie/main amd64 libcc1-0 amd64 14.2.0-19 [42.8 kB]
Get:191 http://deb.debian.org/debian trixie/main amd64 libitm1 amd64 14.2.0-19 [26.0 kB]
Get:192 http://deb.debian.org/debian trixie/main amd64 libasan8 amd64 14.2.0-19 [2725 kB]
Get:193 http://deb.debian.org/debian trixie/main amd64 liblsan0 amd64 14.2.0-19 [1204 kB]
Get:194 http://deb.debian.org/debian trixie/main amd64 libtsan2 amd64 14.2.0-19 [2460 kB]
Get:195 http://deb.debian.org/debian trixie/main amd64 libubsan1 amd64 14.2.0-19 [1074 kB]
Get:196 http://deb.debian.org/debian trixie/main amd64 libhwasan0 amd64 14.2.0-19 [1488 kB]
Get:197 http://deb.debian.org/debian trixie/main amd64 libquadmath0 amd64 14.2.0-19 [145 kB]
Get:198 http://deb.debian.org/debian trixie/main amd64 libgcc-14-dev amd64 14.2.0-19 [2672 kB]
Get:199 http://deb.debian.org/debian trixie/main amd64 gcc-14-x86-64-linux-gnu amd64 14.2.0-19 [21.4 MB]
Get:200 http://deb.debian.org/debian trixie/main amd64 gcc-14 amd64 14.2.0-19 [540 kB]
Get:201 http://deb.debian.org/debian trixie/main amd64 gcc-x86-64-linux-gnu amd64 4:14.2.0-1 [1436 B]
Get:202 http://deb.debian.org/debian trixie/main amd64 gcc amd64 4:14.2.0-1 [5136 B]
Get:203 http://deb.debian.org/debian trixie/main amd64 golang-1.24-doc all 1.24.4-1 [112 kB]
Get:204 http://deb.debian.org/debian trixie/main amd64 golang-1.24-src all 1.24.4-1 [21.2 MB]
Get:205 http://deb.debian.org/debian trixie/main amd64 golang-1.24-go amd64 1.24.4-1 [28.7 MB]
Get:206 http://deb.debian.org/debian trixie/main amd64 golang-1.24 all 1.24.4-1 [16.2 kB]
Get:207 http://deb.debian.org/debian trixie/main amd64 golang-src all 2:1.24~2 [5136 B]
Get:208 http://deb.debian.org/debian trixie/main amd64 golang-go amd64 2:1.24~2 [44.3 kB]
Get:209 http://deb.debian.org/debian trixie/main amd64 golang-doc all 2:1.24~2 [5148 B]
Get:210 http://deb.debian.org/debian trixie/main amd64 golang amd64 2:1.24~2 [5088 B]
Get:211 http://deb.debian.org/debian trixie/main amd64 libc-dev-bin amd64 2.41-12+deb13u4 [60.0 kB]
Get:212 http://deb.debian.org/debian trixie/main amd64 linux-libc-dev all 6.12.107-1 [2919 kB]
Get:213 http://deb.debian.org/debian trixie/main amd64 libcrypt-dev amd64 1:4.4.38-1 [119 kB]
Get:214 http://deb.debian.org/debian trixie/main amd64 rpcsvc-proto amd64 1.4.3-1 [63.3 kB]
Err:215 http://deb.debian.org/debian trixie/main amd64 libc6-dev amd64 2.41-12+deb13u4
  404  Not Found [IP: 151.101.66.132 80]
Get:216 http://deb.debian.org/debian trixie/main amd64 libegl-mesa0 amd64 25.0.7-2+deb13u1 [128 kB]
Get:217 http://deb.debian.org/debian trixie/main amd64 libegl1 amd64 1.7.0-1+b2 [34.6 kB]
Get:218 http://deb.debian.org/debian trixie/main amd64 xorg-sgml-doctools all 1:1.11-1.1 [22.1 kB]
Get:219 http://deb.debian.org/debian trixie/main amd64 x11proto-dev all 2024.1-1 [603 kB]
Get:220 http://deb.debian.org/debian trixie/main amd64 libxau-dev amd64 1:1.0.11-1 [23.6 kB]
Get:221 http://deb.debian.org/debian trixie/main amd64 libxdmcp-dev amd64 1:1.1.5-1 [44.3 kB]
Get:222 http://deb.debian.org/debian trixie/main amd64 xtrans-dev all 1.4.0-1 [98.7 kB]
Get:223 http://deb.debian.org/debian trixie/main amd64 libxcb1-dev amd64 1.17.0-2+b1 [181 kB]
Get:224 http://deb.debian.org/debian trixie/main amd64 libx11-dev amd64 2:1.8.12-1 [894 kB]
Get:225 http://deb.debian.org/debian trixie/main amd64 libglx-dev amd64 1.7.0-1+b2 [15.8 kB]
Get:226 http://deb.debian.org/debian trixie/main amd64 libgl-dev amd64 1.7.0-1+b2 [101 kB]
Get:227 http://deb.debian.org/debian trixie/main amd64 libegl-dev amd64 1.7.0-1+b2 [19.5 kB]
Get:228 http://deb.debian.org/debian trixie/main amd64 libfontenc1 amd64 1:1.1.8-1+b2 [23.3 kB]
Get:229 http://deb.debian.org/debian trixie/main amd64 libglvnd-core-dev amd64 1.7.0-1+b2 [13.4 kB]
Get:230 http://deb.debian.org/debian trixie/main amd64 libgles1 amd64 1.7.0-1+b2 [12.1 kB]
Get:231 http://deb.debian.org/debian trixie/main amd64 libgles2 amd64 1.7.0-1+b2 [17.3 kB]
Get:232 http://deb.debian.org/debian trixie/main amd64 libgles-dev amd64 1.7.0-1+b2 [50.8 kB]
Get:233 http://deb.debian.org/debian trixie/main amd64 libopengl0 amd64 1.7.0-1+b2 [30.9 kB]
Get:234 http://deb.debian.org/debian trixie/main amd64 libopengl-dev amd64 1.7.0-1+b2 [5388 B]
Get:235 http://deb.debian.org/debian trixie/main amd64 libglvnd-dev amd64 1.7.0-1+b2 [5148 B]
Get:236 http://deb.debian.org/debian trixie/main amd64 libgl1-mesa-dev amd64 25.0.7-2+deb13u1 [19.8 kB]
Get:237 http://deb.debian.org/debian trixie/main amd64 libice6 amd64 2:1.1.1-1 [65.4 kB]
Get:238 http://deb.debian.org/debian trixie/main amd64 libpkgconf3 amd64 1.8.1-4 [36.4 kB]
Get:239 http://deb.debian.org/debian trixie/main amd64 libsm6 amd64 2:1.2.6-1 [37.3 kB]
Get:240 http://deb.debian.org/debian trixie/main amd64 libunwind8 amd64 1.8.1-0.1 [56.3 kB]
Get:241 http://deb.debian.org/debian trixie/main amd64 libv4lconvert0t64 amd64 1.30.1-1 [152 kB]
Get:242 http://deb.debian.org/debian trixie/main amd64 libv4l-0t64 amd64 1.30.1-1 [116 kB]
Get:243 http://deb.debian.org/debian trixie/main amd64 libv4l2rds0t64 amd64 1.30.1-1 [88.2 kB]
Get:244 http://deb.debian.org/debian trixie/main amd64 libxt6t64 amd64 1:1.2.1-1.2+b2 [188 kB]
Get:245 http://deb.debian.org/debian trixie/main amd64 libxmu6 amd64 2:1.1.3-3+b4 [59.0 kB]
Get:246 http://deb.debian.org/debian trixie/main amd64 libxpm4 amd64 1:3.5.17-1+deb13u1 [55.9 kB]
Get:247 http://deb.debian.org/debian trixie/main amd64 libxaw7 amd64 2:1.0.16-1 [212 kB]
Get:248 http://deb.debian.org/debian trixie/main amd64 libxrender-dev amd64 1:0.9.12-1 [39.0 kB]
Get:249 http://deb.debian.org/debian trixie/main amd64 libxfixes-dev amd64 1:6.0.0-2+b4 [22.4 kB]
Get:250 http://deb.debian.org/debian trixie/main amd64 libxcursor-dev amd64 1:1.2.3-1 [51.2 kB]
Get:251 http://deb.debian.org/debian trixie/main amd64 libxext-dev amd64 2:1.3.4-1+b3 [104 kB]
Get:252 http://deb.debian.org/debian trixie/main amd64 libxfont2 amd64 1:2.0.6-1+deb13u1 [133 kB]
Get:253 http://deb.debian.org/debian trixie/main amd64 libxi-dev amd64 2:1.8.2-1 [241 kB]
Get:254 http://deb.debian.org/debian trixie/main amd64 libxinerama1 amd64 2:1.1.4-3+b4 [16.0 kB]
Get:255 http://deb.debian.org/debian trixie/main amd64 libxinerama-dev amd64 2:1.1.4-3+b4 [18.4 kB]
Get:256 http://deb.debian.org/debian trixie/main amd64 libxkbfile1 amd64 1:1.1.0-1+b4 [76.5 kB]
Get:257 http://deb.debian.org/debian trixie/main amd64 libxrandr-dev amd64 2:1.5.4-1+b3 [44.4 kB]
Get:258 http://deb.debian.org/debian trixie/main amd64 libxxf86vm-dev amd64 1:1.1.4-1+b4 [24.1 kB]
Get:259 http://deb.debian.org/debian trixie/main amd64 pkgconf-bin amd64 1.8.1-4 [30.2 kB]
Get:260 http://deb.debian.org/debian trixie/main amd64 pkgconf amd64 1.8.1-4 [26.2 kB]
Get:261 http://deb.debian.org/debian trixie/main amd64 pkg-config amd64 1.8.1-4 [14.0 kB]
Get:262 http://deb.debian.org/debian trixie/main amd64 v4l-utils amd64 1.30.1-1 [765 kB]
Get:263 http://deb.debian.org/debian trixie/main amd64 x11-xkb-utils amd64 7.7+9 [159 kB]
Fetched 235 MB in 1min 14s (3170 kB/s)
E: Failed to fetch http://security.debian.org/debian-security/pool/updates/main/j/jpeg-xl/libjxl0.11_0.11.2-0.1%7edeb13u2_amd64.deb  404  Not Found [IP: 151.101.2.132 80]
E: Failed to fetch http://deb.debian.org/debian/pool/main/libr/librsvg/librsvg2-2_2.60.0%2bdfsg-1_amd64.deb  404  Not Found [IP: 151.101.66.132 80]
E: Failed to fetch http://deb.debian.org/debian/pool/main/g/glibc/libc6-dev_2.41-12%2bdeb13u4_amd64.deb  404  Not Found [IP: 151.101.66.132 80]
E: Unable to fetch some archives, maybe run apt-get update or try with --fix-missing?

```

Install exit code: 100
Get:1 http://deb.debian.org/debian trixie InRelease [140 kB]
Get:2 http://security.debian.org/debian-security trixie-security InRelease [43.4 kB]
Get:3 http://security.debian.org/debian-security trixie-security/main Sources [270 kB]
Get:4 http://deb.debian.org/debian trixie-updates InRelease [47.3 kB]
Get:5 http://deb.debian.org/debian trixie/main Sources [10.5 MB]
Get:6 http://security.debian.org/debian-security trixie-security/main amd64 Packages [313 kB]
Get:7 http://security.debian.org/debian-security trixie-security/main Translation-en [189 kB]
Get:8 http://deb.debian.org/debian trixie/non-free-firmware Sources [6544 B]
Get:9 http://deb.debian.org/debian trixie/main amd64 Packages [9679 kB]
Get:10 http://deb.debian.org/debian trixie/main Translation-en [6486 kB]
Get:11 http://deb.debian.org/debian trixie/non-free-firmware amd64 Packages [6892 B]
Get:12 http://deb.debian.org/debian trixie-updates/main Sources.diff/Index [8361 B]
Get:13 http://deb.debian.org/debian trixie-updates/main amd64 Packages.diff/Index [8361 B]
Get:14 http://deb.debian.org/debian trixie-updates/main Translation-en.diff/Index [7239 B]
Get:15 http://deb.debian.org/debian trixie-updates/main Sources T-2026-11-05-1401.10-F-2026-10-22-2004.53.pdiff [1363 B]
Get:16 http://deb.debian.org/debian trixie-updates/main amd64 Packages T-2026-11-05-1401.10-F-2026-10-22-2004.53.pdiff [1053 B]
Get:15 http://deb.debian.org/debian trixie-updates/main Sources T-2026-11-05-1401.10-F-2026-10-22-2004.53.pdiff [1363 B]
Get:16 http://deb.debian.org/debian trixie-updates/main amd64 Packages T-2026-11-05-1401.10-F-2026-10-22-2004.53.pdiff [1053 B]
Get:17 http://deb.debian.org/debian trixie-updates/main Translation-en T-2026-10-30-1402.07-F-2026-10-22-2004.53.pdiff [935 B]
Get:17 http://deb.debian.org/debian trixie-updates/main Translation-en T-2026-10-30-1402.07-F-2026-10-22-2004.53.pdiff [935 B]
Fetched 27.7 MB in 11s (2499 kB/s)
Reading package lists...

## Refresh required by stale package URLs

First attempt failed before unpack with404 for libjxl0.11, librsvg2-2, libc6-dev. Initial plan240MB download/925MB installed. Coordinator approved replacing umbrella golang with golang-go to avoid unneeded documentation. No additional feature packages added.

```sh
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get update
```

```text

```
Update exit code:0

## Refreshed minimal plan

```text
NOTE: This is only a simulation!
      apt-get needs root privileges for real execution.
      Keep also in mind that locking is deactivated,
      so don't depend on the relevance to the real current situation!
Reading package lists...
Building dependency tree...
Reading state information...
xauth is already the newest version (1:1.1.2-1.1).
xauth set to manually installed.
The following additional packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu fontconfig fontconfig-config
  fonts-dejavu-core fonts-dejavu-mono gcc-14 gcc-14-x86-64-linux-gnu
  gcc-x86-64-linux-gnu golang-1.24-go golang-1.24-src golang-src libaom3
  libasan8 libass9 libasyncns0 libavc1394-0 libavcodec61 libavdevice61
  libavfilter10 libavformat61 libavutil59 libbinutils libblas3 libbluray2
  libbs2b0 libc-bin libc-dev-bin libc-l10n libc6 libcaca0 libcairo-gobject2
  libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64 libcdio19t64
  libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev libctf-nobfd0 libctf0
  libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0 libdeflate0 libdrm-amdgpu1
  libdrm-common libdrm-intel1 libdrm2 libdvdnav4 libdvdread8t64 libegl-dev
  libegl-mesa0 libegl1 libfftw3-double3 libflac14 libflite1 libfontconfig1
  libfontenc1 libfribidi0 libgbm1 libgcc-14-dev libgdk-pixbuf-2.0-0
  libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1 libgles-dev libgles1
  libgles2 libglvnd-core-dev libglvnd-dev libglvnd0 libglx-dev libglx-mesa0
  libglx0 libgme0 libgomp1 libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b
  libhwasan0 libhwy1t64 libice6 libiec61883-0 libisl23 libitm1
  libjack-jackd2-0 libjbig0 libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2
  liblerc4 liblilv-0-0 libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3
  libmpfr6 libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0
  libopenal-data libopenal1 libopengl-dev libopengl0 libopenjp2-7
  libopenmpt0t64 libopus0 libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0
  libpciaccess0 libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349
  libpocketsphinx3 libpostproc58 libpulse0 libquadmath0 librabbitmq4
  librav1e0.7 libraw1394-11 librist4 librsvg2-2 librubberband2 libsamplerate0
  libsdl2-2.0-0 libsensors-config libsensors5 libserd-0-0 libsframe1
  libsharpyuv0 libshine3 libsm6 libsnappy1v5 libsndfile1 libsodium23
  libsord-0-0 libsoxr0 libspeex1 libsphinxbase3t64 libsratom-0-0
  libsrt1.5-gnutls libssh-4 libsvtav1enc2 libswresample5 libswscale8
  libthai-data libthai0 libtheoradec1 libtheoraenc1 libtiff6 libtsan2
  libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8 libv4l-0t64
  libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2 libvdpau1
  libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2 libvpx9
  libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-xcb1 libx264-164 libx265-215
  libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0 libxcb-randr0
  libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1 libxcb-xfixes0
  libxcb1-dev libxcursor1 libxdmcp-dev libxext-dev libxfixes-dev libxfixes3
  libxfont2 libxi6 libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1 libxt6t64 libxv1
  libxvidcore4 libxxf86vm1 libz3-4 libzimg2 libzix-0-0 libzmq5 libzvbi-common
  libzvbi0t64 linux-libc-dev locales mesa-libgallium ocl-icd-libopencl1
  pkgconf pkgconf-bin rpcsvc-proto x11-common x11-xkb-utils x11proto-dev
  xorg-sgml-doctools xserver-common xtrans-dev
Suggested packages:
  binutils-doc gprofng-gui binutils-gold cpp-doc gcc-14-locales cpp-14-doc
  ffmpeg-doc gcc-multilib make manpages-dev autoconf automake libtool flex
  bison gdb gcc-doc gcc-14-multilib gcc-14-doc gdb-x86-64-linux-gnu bzr | brz
  mercurial subversion libcuda1 libnvcuvid1 libnvidia-encode1 libbluray-bdj
  libc-devtools glibc-doc libdvdcss2 libfftw3-bin libfftw3-dev jackd2
  liblcms2-utils libportaudio2 libsndio7.0 opus-tools pulseaudio
  libraw1394-doc librsvg2-bin xdg-utils lm-sensors serdi sordi speex
  libx11-doc libxcb-doc libxext-doc opencl-icd
Recommended packages:
  g++ libaacs0 manpages-dev default-libdecor-0-plugin-1 | libdecor-0-plugin-1
  libgdk-pixbuf2.0-bin pocketsphinx-en-us librsvg2-common va-driver-all
  | va-driver vdpau-driver-all | vdpau-driver mesa-vulkan-drivers | vulkan-icd
  xfonts-base
The following NEW packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu ffmpeg fontconfig
  fontconfig-config fonts-dejavu-core fonts-dejavu-mono gcc gcc-14
  gcc-14-x86-64-linux-gnu gcc-x86-64-linux-gnu golang-1.24-go golang-1.24-src
  golang-go golang-src libaom3 libasan8 libass9 libasyncns0 libavc1394-0
  libavcodec61 libavdevice61 libavfilter10 libavformat61 libavutil59
  libbinutils libblas3 libbluray2 libbs2b0 libc-dev-bin libc6-dev libcaca0
  libcairo-gobject2 libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64
  libcdio19t64 libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev
  libctf-nobfd0 libctf0 libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0
  libdeflate0 libdrm-amdgpu1 libdrm-common libdrm-intel1 libdrm2 libdvdnav4
  libdvdread8t64 libegl-dev libegl-mesa0 libegl1 libfftw3-double3 libflac14
  libflite1 libfontconfig1 libfontenc1 libfribidi0 libgbm1 libgcc-14-dev
  libgdk-pixbuf-2.0-0 libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1
  libgl1-mesa-dev libgl1-mesa-dri libgles-dev libgles1 libgles2
  libglvnd-core-dev libglvnd-dev libglvnd0 libglx-dev libglx-mesa0 libglx0
  libgme0 libgomp1 libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0
  libhwy1t64 libice6 libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0
  libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0
  libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6
  libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0 libopenal-data
  libopenal1 libopengl-dev libopengl0 libopenjp2-7 libopenmpt0t64 libopus0
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0
  libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3
  libpostproc58 libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11
  librist4 librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0
  libsensors-config libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3
  libsm6 libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-dev libx11-xcb1 libx264-164
  libx265-215 libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0
  libxcb-randr0 libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1
  libxcb-xfixes0 libxcb1-dev libxcursor-dev libxcursor1 libxdmcp-dev
  libxext-dev libxfixes-dev libxfixes3 libxfont2 libxi-dev libxi6
  libxinerama-dev libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr-dev libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1
  libxt6t64 libxv1 libxvidcore4 libxxf86vm-dev libxxf86vm1 libz3-4 libzimg2
  libzix-0-0 libzmq5 libzvbi-common libzvbi0t64 linux-libc-dev mesa-libgallium
  ocl-icd-libopencl1 pkg-config pkgconf pkgconf-bin rpcsvc-proto v4l-utils
  x11-common x11-xkb-utils x11proto-dev xorg-sgml-doctools xserver-common
  xtrans-dev xvfb
The following packages will be upgraded:
  libc-bin libc-l10n libc6 locales
4 upgraded, 259 newly installed, 0 to remove and 48 not upgraded.
Inst libc6 [2.41-12+deb13u4] (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Conf libc6 (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Inst libc-bin [2.41-12+deb13u4] (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Conf libc-bin (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Inst libc-l10n [2.41-12+deb13u4] (2.41-12+deb13u5 Debian:13.8/stable [all])
Inst locales [2.41-12+deb13u4] (2.41-12+deb13u5 Debian:13.8/stable [all])
Inst libsframe1 (2.44-3 Debian:13.8/stable [amd64])
Inst binutils-common (2.44-3 Debian:13.8/stable [amd64])
Inst libbinutils (2.44-3 Debian:13.8/stable [amd64])
Inst libgprofng0 (2.44-3 Debian:13.8/stable [amd64])
Inst libctf-nobfd0 (2.44-3 Debian:13.8/stable [amd64])
Inst libctf0 (2.44-3 Debian:13.8/stable [amd64])
Inst binutils-x86-64-linux-gnu (2.44-3 Debian:13.8/stable [amd64])
Inst binutils (2.44-3 Debian:13.8/stable [amd64])
Inst libisl23 (0.27-1 Debian:13.8/stable [amd64])
Inst libmpfr6 (4.2.2-1 Debian:13.8/stable [amd64])
Inst libmpc3 (1.3.1-1+b3 Debian:13.8/stable [amd64])
Inst cpp-14-x86-64-linux-gnu (14.2.0-19 Debian:13.8/stable [amd64])
Inst cpp-14 (14.2.0-19 Debian:13.8/stable [amd64])
Inst cpp-x86-64-linux-gnu (4:14.2.0-1 Debian:13.8/stable [amd64])
Inst cpp (4:14.2.0-1 Debian:13.8/stable [amd64])
Inst libaom3 (3.12.1-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libdrm-common (2.4.124-2 Debian:13.8/stable [all])
Inst libdrm2 (2.4.124-2 Debian:13.8/stable [amd64])
Inst libva2 (2.22.0-3 Debian:13.8/stable [amd64])
Inst libva-drm2 (2.22.0-3 Debian:13.8/stable [amd64])
Inst libx11-xcb1 (2:1.8.12-1 Debian:13.8/stable [amd64])
Inst libxcb-dri3-0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxfixes3 (1:6.0.0-2+b4 Debian:13.8/stable [amd64])
Inst libva-x11-2 (2.22.0-3 Debian:13.8/stable [amd64])
Inst libvdpau1 (1.5-3+b1 Debian:13.8/stable [amd64])
Inst libvpl2 (1:2.14.0-1+b1 Debian:13.8/stable [amd64])
Inst ocl-icd-libopencl1 (2.3.3-1 Debian:13.8/stable [amd64])
Inst libavutil59 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst fonts-dejavu-mono (2.37-8 Debian:13.8/stable [all])
Inst fonts-dejavu-core (2.37-8 Debian:13.8/stable [all])
Inst fontconfig-config (2.15.0-2.3 Debian:13.8/stable [amd64])
Inst libfontconfig1 (2.15.0-2.3 Debian:13.8/stable [amd64])
Inst libpixman-1-0 (0.44.0-3 Debian:13.8/stable [amd64])
Inst libxcb-render0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxcb-shm0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxrender1 (1:0.9.12-1 Debian:13.8/stable [amd64])
Inst libcairo2 (1.18.4-1+b1 Debian:13.8/stable [amd64])
Inst libcodec2-1.2 (1.2.0-3 Debian:13.8/stable [amd64])
Inst libdav1d7 (1.5.1-1 Debian:13.8/stable [amd64])
Inst libgsm1 (1.0.22-1+b2 Debian:13.8/stable [amd64])
Inst libhwy1t64 (1.2.0-2+b2 Debian:13.8/stable [amd64])
Inst liblcms2-2 (2.16-2+deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libjxl0.11 (0.11.2-0.1~deb13u3 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libmp3lame0 (3.100-6+b3 Debian:13.8/stable [amd64])
Inst libopenjp2-7 (2.5.3-2.1~deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libopus0 (1.5.2-2 Debian:13.8/stable [amd64])
Inst librav1e0.7 (0.7.1-9+b2 Debian:13.8/stable [amd64])
Inst libcairo-gobject2 (1.18.4-1+b1 Debian:13.8/stable [amd64])
Inst libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [all])
Inst libjpeg62-turbo (1:2.1.5-4 Debian:13.8/stable [amd64])
Inst libdeflate0 (1.23-2 Debian:13.8/stable [amd64])
Inst libjbig0 (2.1-6.1+b2 Debian:13.8/stable [amd64])
Inst liblerc4 (4.0.0+ds-5 Debian:13.8/stable [amd64])
Inst libsharpyuv0 (1.5.0-0.1 Debian:13.8/stable [amd64])
Inst libwebp7 (1.5.0-0.1 Debian:13.8/stable [amd64])
Inst libtiff6 (4.7.0-3+deb13u3 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libgdk-pixbuf-2.0-0 (2.42.12+dfsg-4+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst fontconfig (2.15.0-2.3 Debian:13.8/stable [amd64])
Inst libfribidi0 (1.0.16-1 Debian:13.8/stable [amd64])
Inst libgraphite2-3 (1.3.14-2+deb13u1 Debian:13.8/stable [amd64])
Inst libharfbuzz0b (10.2.0-1+deb13u1 Debian:13.8/stable [amd64])
Inst libthai-data (0.1.29-2 Debian:13.8/stable [all])
Inst libdatrie1 (0.2.13-3+b1 Debian:13.8/stable [amd64])
Inst libthai0 (0.1.29-2+b1 Debian:13.8/stable [amd64])
Inst libpango-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Inst libpangoft2-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Inst libpangocairo-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Inst librsvg2-2 (2.60.0+dfsg-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libshine3 (3.1.1-2+b2 Debian:13.8/stable [amd64])
Inst libsnappy1v5 (1.2.2-1 Debian:13.8/stable [amd64])
Inst libspeex1 (1.2.1-3 Debian:13.8/stable [amd64])
Inst libsvtav1enc2 (2.3.0+dfsg-1 Debian:13.8/stable [amd64])
Inst libgomp1 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libsoxr0 (0.1.3-4+b2 Debian:13.8/stable [amd64])
Inst libswresample5 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libtheoradec1 (1.2.0~alpha1+dfsg-6 Debian:13.8/stable [amd64])
Inst libogg0 (1.3.5-3+b2 Debian:13.8/stable [amd64])
Inst libtheoraenc1 (1.2.0~alpha1+dfsg-6 Debian:13.8/stable [amd64])
Inst libtwolame0 (0.4.0-2+b2 Debian:13.8/stable [amd64])
Inst libvorbis0a (1.3.7-3 Debian:13.8/stable [amd64])
Inst libvorbisenc2 (1.3.7-3 Debian:13.8/stable [amd64])
Inst libvpx9 (1.15.0-2.1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libwebpmux3 (1.5.0-0.1 Debian:13.8/stable [amd64])
Inst libx264-164 (2:0.164.3108+git31e19f9-2+b1 Debian:13.8/stable [amd64])
Inst libnuma1 (2.0.19-1 Debian:13.8/stable [amd64])
Inst libx265-215 (4.1-2 Debian:13.8/stable [amd64])
Inst libxvidcore4 (2:1.3.7-1+b2 Debian:13.8/stable [amd64])
Inst libzvbi-common (0.2.44-1 Debian:13.8/stable [all])
Inst libzvbi0t64 (0.2.44-1 Debian:13.8/stable [amd64])
Inst libavcodec61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libraw1394-11 (2.1.2-2+b2 Debian:13.8/stable [amd64])
Inst libavc1394-0 (0.5.4-5+b2 Debian:13.8/stable [amd64])
Inst libunibreak6 (6.1-3 Debian:13.8/stable [amd64])
Inst libass9 (1:0.17.3-1+deb13u1 Debian:13.8/stable [amd64])
Inst libudfread0 (1.1.2-1+b2 Debian:13.8/stable [amd64])
Inst libbluray2 (1:1.3.4-1+b2 Debian:13.8/stable [amd64])
Inst libchromaprint1 (1.5.1-7 Debian:13.8/stable [amd64])
Inst libdvdread8t64 (6.1.3-2 Debian:13.8/stable [amd64])
Inst libdvdnav4 (6.1.1-3+b1 Debian:13.8/stable [amd64])
Inst libgme0 (0.6.3-7+b2 Debian:13.8/stable [amd64])
Inst libmpg123-0t64 (1.32.10-1+deb13u1 Debian:13.8/stable [amd64])
Inst libvorbisfile3 (1.3.7-3 Debian:13.8/stable [amd64])
Inst libopenmpt0t64 (0.7.13-1+b1 Debian:13.8/stable [amd64])
Inst librabbitmq4 (0.15.0-1+deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libcjson1 (1.7.18-3.1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libmbedcrypto16 (3.6.6-0.1~deb13u1 Debian:13.8/stable [amd64])
Inst librist4 (0.2.11+dfsg-1 Debian:13.8/stable [amd64])
Inst libsrt1.5-gnutls (1.5.4-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libssh-4 (0.11.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libnorm1t64 (1.5.9+dfsg-3.1+b2 Debian:13.8/stable [amd64])
Inst libpgm-5.3-0t64 (5.3.128~dfsg-2.1+b1 Debian:13.8/stable [amd64])
Inst libsodium23 (1.0.18-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libzmq5 (4.3.5-1+b3 Debian:13.8/stable [amd64])
Inst libavformat61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libbs2b0 (3.1.0+dfsg-8+b1 Debian:13.8/stable [amd64])
Inst libflite1 (2.2-7 Debian:13.8/stable [amd64])
Inst libserd-0-0 (0.32.4-1 Debian:13.8/stable [amd64])
Inst libzix-0-0 (0.6.2-1 Debian:13.8/stable [amd64])
Inst libsord-0-0 (0.16.18-1 Debian:13.8/stable [amd64])
Inst libsratom-0-0 (0.6.18-1 Debian:13.8/stable [amd64])
Inst liblilv-0-0 (0.24.26-1 Debian:13.8/stable [amd64])
Inst libmysofa1 (1.3.3+dfsg-1 Debian:13.8/stable [amd64])
Inst libvulkan1 (1.4.309.0-1 Debian:13.8/stable [amd64])
Inst libplacebo349 (7.349.0-3 Debian:13.8/stable [amd64])
Inst libblas3 (3.12.1-6 Debian:13.8/stable [amd64])
Inst libgfortran5 (14.2.0-19 Debian:13.8/stable [amd64])
Inst liblapack3 (3.12.1-6 Debian:13.8/stable [amd64])
Inst libasyncns0 (0.8-6+b5 Debian:13.8/stable [amd64])
Inst libflac14 (1.5.0+ds-2 Debian:13.8/stable [amd64])
Inst libsndfile1 (1.2.2-2+deb13u1 Debian:13.8/stable [amd64])
Inst libpulse0 (17.0+dfsg1-2+b1 Debian:13.8/stable [amd64])
Inst libsphinxbase3t64 (0.8+5prealpha+1-21+b1 Debian:13.8/stable [amd64])
Inst libpocketsphinx3 (0.8+5prealpha+1-15+b4 Debian:13.8/stable [amd64])
Inst libpostproc58 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libfftw3-double3 (3.3.10-2+b1 Debian:13.8/stable [amd64])
Inst libsamplerate0 (0.2.2-4+b2 Debian:13.8/stable [amd64])
Inst librubberband2 (3.3.0+dfsg-2+b3 Debian:13.8/stable [amd64])
Inst libswscale8 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libvidstab1.1 (1.1.0-2+b2 Debian:13.8/stable [amd64])
Inst libzimg2 (3.0.5+ds1-1+b2 Debian:13.8/stable [amd64])
Inst libavfilter10 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libcaca0 (0.99.beta20-5+deb13u1 Debian:13.8/stable [amd64])
Inst libcdio19t64 (2.2.0-4.1~deb13u1 Debian:13.8/stable [amd64])
Inst libcdio-cdda2t64 (10.2+2.0.2-1+b1 Debian:13.8/stable [amd64])
Inst libcdio-paranoia2t64 (10.2+2.0.2-1+b1 Debian:13.8/stable [amd64])
Inst libdc1394-25 (2.2.6-5 Debian:13.8/stable [amd64])
Inst libglvnd0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libxcb-glx0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxcb-present0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxcb-xfixes0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxxf86vm1 (1:1.1.4-1+b4 Debian:13.8/stable [amd64])
Inst libdrm-amdgpu1 (2.4.124-2 Debian:13.8/stable [amd64])
Inst libpciaccess0 (0.17-3+b3 Debian:13.8/stable [amd64])
Inst libdrm-intel1 (2.4.124-2 Debian:13.8/stable [amd64])
Inst libz3-4 (4.13.3-1 Debian:13.8/stable [amd64])
Inst libllvm19 (1:19.1.7-3+b1 Debian:13.8/stable [amd64])
Inst libsensors-config (1:3.6.2-2 Debian:13.8/stable [all])
Inst libsensors5 (1:3.6.2-2 Debian:13.8/stable [amd64])
Inst libxcb-randr0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxcb-sync1 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxshmfence1 (1.3.3-1 Debian:13.8/stable [amd64])
Inst mesa-libgallium (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libwayland-server0 (1.23.1-3 Debian:13.8/stable [amd64])
Inst libgbm1 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libgl1-mesa-dri (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libglx-mesa0 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libglx0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgl1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libiec61883-0 (1.2.0-7 Debian:13.8/stable [amd64])
Inst libjack-jackd2-0 (1.9.22~dfsg-4 Debian:13.8/stable [amd64])
Inst libopenal-data (1:1.24.2-1 Debian:13.8/stable [all])
Inst libopenal1 (1:1.24.2-1 Debian:13.8/stable [amd64])
Inst libwayland-client0 (1.23.1-3 Debian:13.8/stable [amd64])
Inst libdecor-0-0 (0.2.2-2 Debian:13.8/stable [amd64])
Inst libwayland-cursor0 (1.23.1-3 Debian:13.8/stable [amd64])
Inst libwayland-egl1 (1.23.1-3 Debian:13.8/stable [amd64])
Inst libxcursor1 (1:1.2.3-1 Debian:13.8/stable [amd64])
Inst libxi6 (2:1.8.2-1 Debian:13.8/stable [amd64])
Inst libxkbcommon0 (1.7.0-2 Debian:13.8/stable [amd64])
Inst libxrandr2 (2:1.5.4-1+b3 Debian:13.8/stable [amd64])
Inst x11-common (1:7.7+24+deb13u1 Debian:13.8/stable [all])
Inst libxss1 (1:1.2.3-1+b3 Debian:13.8/stable [amd64])
Inst libsdl2-2.0-0 (2.32.4+dfsg-1 Debian:13.8/stable [amd64])
Inst libxcb-shape0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libxv1 (2:1.0.11-1.1+b3 Debian:13.8/stable [amd64])
Inst libavdevice61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst ffmpeg (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libcc1-0 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libitm1 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libasan8 (14.2.0-19 Debian:13.8/stable [amd64])
Inst liblsan0 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libtsan2 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libubsan1 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libhwasan0 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libquadmath0 (14.2.0-19 Debian:13.8/stable [amd64])
Inst libgcc-14-dev (14.2.0-19 Debian:13.8/stable [amd64])
Inst gcc-14-x86-64-linux-gnu (14.2.0-19 Debian:13.8/stable [amd64])
Inst gcc-14 (14.2.0-19 Debian:13.8/stable [amd64])
Inst gcc-x86-64-linux-gnu (4:14.2.0-1 Debian:13.8/stable [amd64])
Inst gcc (4:14.2.0-1 Debian:13.8/stable [amd64])
Inst golang-1.24-src (1.24.4-1 Debian:13.8/stable [all])
Inst golang-1.24-go (1.24.4-1 Debian:13.8/stable [amd64])
Inst golang-src (2:1.24~2 Debian:13.8/stable [all])
Inst golang-go (2:1.24~2 Debian:13.8/stable [amd64])
Inst libc-dev-bin (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Inst linux-libc-dev (6.12.118-1 Debian-Security:13/stable-security [all])
Inst libcrypt-dev (1:4.4.38-1 Debian:13.8/stable [amd64])
Inst rpcsvc-proto (1.4.3-1 Debian:13.8/stable [amd64])
Inst libc6-dev (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Inst libegl-mesa0 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libegl1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst xorg-sgml-doctools (1:1.11-1.1 Debian:13.8/stable [all])
Inst x11proto-dev (2024.1-1 Debian:13.8/stable [all])
Inst libxau-dev (1:1.0.11-1 Debian:13.8/stable [amd64])
Inst libxdmcp-dev (1:1.1.5-1 Debian:13.8/stable [amd64])
Inst xtrans-dev (1.4.0-1 Debian:13.8/stable [all])
Inst libxcb1-dev (1.17.0-2+b1 Debian:13.8/stable [amd64])
Inst libx11-dev (2:1.8.12-1 Debian:13.8/stable [amd64])
Inst libglx-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libegl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libfontenc1 (1:1.1.8-1+b2 Debian:13.8/stable [amd64])
Inst libglvnd-core-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgles1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgles2 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgles-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libopengl0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libopengl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libglvnd-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Inst libgl1-mesa-dev (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Inst libice6 (2:1.1.1-1 Debian:13.8/stable [amd64])
Inst libpkgconf3 (1.8.1-4 Debian:13.8/stable [amd64])
Inst libsm6 (2:1.2.6-1 Debian:13.8/stable [amd64])
Inst libunwind8 (1.8.1-0.1 Debian:13.8/stable [amd64])
Inst libv4lconvert0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Inst libv4l-0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Inst libv4l2rds0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Inst libxt6t64 (1:1.2.1-1.2+b2 Debian:13.8/stable [amd64])
Inst libxmu6 (2:1.1.3-3+b4 Debian:13.8/stable [amd64])
Inst libxpm4 (1:3.5.17-1+deb13u1 Debian:13.8/stable [amd64])
Inst libxaw7 (2:1.0.16-1 Debian:13.8/stable [amd64])
Inst libxrender-dev (1:0.9.12-1 Debian:13.8/stable [amd64])
Inst libxfixes-dev (1:6.0.0-2+b4 Debian:13.8/stable [amd64])
Inst libxcursor-dev (1:1.2.3-1 Debian:13.8/stable [amd64])
Inst libxext-dev (2:1.3.4-1+b3 Debian:13.8/stable [amd64])
Inst libxfont2 (1:2.0.6-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Inst libxi-dev (2:1.8.2-1 Debian:13.8/stable [amd64])
Inst libxinerama1 (2:1.1.4-3+b4 Debian:13.8/stable [amd64])
Inst libxinerama-dev (2:1.1.4-3+b4 Debian:13.8/stable [amd64])
Inst libxkbfile1 (1:1.1.0-1+b4 Debian:13.8/stable [amd64])
Inst libxrandr-dev (2:1.5.4-1+b3 Debian:13.8/stable [amd64])
Inst libxxf86vm-dev (1:1.1.4-1+b4 Debian:13.8/stable [amd64])
Inst pkgconf-bin (1.8.1-4 Debian:13.8/stable [amd64])
Inst pkgconf (1.8.1-4 Debian:13.8/stable [amd64])
Inst pkg-config (1.8.1-4 Debian:13.8/stable [amd64])
Inst v4l-utils (1.30.1-1 Debian:13.8/stable [amd64])
Inst x11-xkb-utils (7.7+9 Debian:13.8/stable [amd64])
Inst xserver-common (2:21.1.16-1.3+deb13u4 Debian:13.8/stable, Debian-Security:13/stable-security [all])
Inst xvfb (2:21.1.16-1.3+deb13u4 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libc-l10n (2.41-12+deb13u5 Debian:13.8/stable [all])
Conf locales (2.41-12+deb13u5 Debian:13.8/stable [all])
Conf libsframe1 (2.44-3 Debian:13.8/stable [amd64])
Conf binutils-common (2.44-3 Debian:13.8/stable [amd64])
Conf libbinutils (2.44-3 Debian:13.8/stable [amd64])
Conf libgprofng0 (2.44-3 Debian:13.8/stable [amd64])
Conf libctf-nobfd0 (2.44-3 Debian:13.8/stable [amd64])
Conf libctf0 (2.44-3 Debian:13.8/stable [amd64])
Conf binutils-x86-64-linux-gnu (2.44-3 Debian:13.8/stable [amd64])
Conf binutils (2.44-3 Debian:13.8/stable [amd64])
Conf libisl23 (0.27-1 Debian:13.8/stable [amd64])
Conf libmpfr6 (4.2.2-1 Debian:13.8/stable [amd64])
Conf libmpc3 (1.3.1-1+b3 Debian:13.8/stable [amd64])
Conf cpp-14-x86-64-linux-gnu (14.2.0-19 Debian:13.8/stable [amd64])
Conf cpp-14 (14.2.0-19 Debian:13.8/stable [amd64])
Conf cpp-x86-64-linux-gnu (4:14.2.0-1 Debian:13.8/stable [amd64])
Conf cpp (4:14.2.0-1 Debian:13.8/stable [amd64])
Conf libaom3 (3.12.1-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libdrm-common (2.4.124-2 Debian:13.8/stable [all])
Conf libdrm2 (2.4.124-2 Debian:13.8/stable [amd64])
Conf libva2 (2.22.0-3 Debian:13.8/stable [amd64])
Conf libva-drm2 (2.22.0-3 Debian:13.8/stable [amd64])
Conf libx11-xcb1 (2:1.8.12-1 Debian:13.8/stable [amd64])
Conf libxcb-dri3-0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxfixes3 (1:6.0.0-2+b4 Debian:13.8/stable [amd64])
Conf libva-x11-2 (2.22.0-3 Debian:13.8/stable [amd64])
Conf libvdpau1 (1.5-3+b1 Debian:13.8/stable [amd64])
Conf libvpl2 (1:2.14.0-1+b1 Debian:13.8/stable [amd64])
Conf ocl-icd-libopencl1 (2.3.3-1 Debian:13.8/stable [amd64])
Conf libavutil59 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf fonts-dejavu-mono (2.37-8 Debian:13.8/stable [all])
Conf fonts-dejavu-core (2.37-8 Debian:13.8/stable [all])
Conf fontconfig-config (2.15.0-2.3 Debian:13.8/stable [amd64])
Conf libfontconfig1 (2.15.0-2.3 Debian:13.8/stable [amd64])
Conf libpixman-1-0 (0.44.0-3 Debian:13.8/stable [amd64])
Conf libxcb-render0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxcb-shm0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxrender1 (1:0.9.12-1 Debian:13.8/stable [amd64])
Conf libcairo2 (1.18.4-1+b1 Debian:13.8/stable [amd64])
Conf libcodec2-1.2 (1.2.0-3 Debian:13.8/stable [amd64])
Conf libdav1d7 (1.5.1-1 Debian:13.8/stable [amd64])
Conf libgsm1 (1.0.22-1+b2 Debian:13.8/stable [amd64])
Conf libhwy1t64 (1.2.0-2+b2 Debian:13.8/stable [amd64])
Conf liblcms2-2 (2.16-2+deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libjxl0.11 (0.11.2-0.1~deb13u3 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libmp3lame0 (3.100-6+b3 Debian:13.8/stable [amd64])
Conf libopenjp2-7 (2.5.3-2.1~deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libopus0 (1.5.2-2 Debian:13.8/stable [amd64])
Conf librav1e0.7 (0.7.1-9+b2 Debian:13.8/stable [amd64])
Conf libcairo-gobject2 (1.18.4-1+b1 Debian:13.8/stable [amd64])
Conf libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [all])
Conf libjpeg62-turbo (1:2.1.5-4 Debian:13.8/stable [amd64])
Conf libdeflate0 (1.23-2 Debian:13.8/stable [amd64])
Conf libjbig0 (2.1-6.1+b2 Debian:13.8/stable [amd64])
Conf liblerc4 (4.0.0+ds-5 Debian:13.8/stable [amd64])
Conf libsharpyuv0 (1.5.0-0.1 Debian:13.8/stable [amd64])
Conf libwebp7 (1.5.0-0.1 Debian:13.8/stable [amd64])
Conf libtiff6 (4.7.0-3+deb13u3 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libgdk-pixbuf-2.0-0 (2.42.12+dfsg-4+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf fontconfig (2.15.0-2.3 Debian:13.8/stable [amd64])
Conf libfribidi0 (1.0.16-1 Debian:13.8/stable [amd64])
Conf libgraphite2-3 (1.3.14-2+deb13u1 Debian:13.8/stable [amd64])
Conf libharfbuzz0b (10.2.0-1+deb13u1 Debian:13.8/stable [amd64])
Conf libthai-data (0.1.29-2 Debian:13.8/stable [all])
Conf libdatrie1 (0.2.13-3+b1 Debian:13.8/stable [amd64])
Conf libthai0 (0.1.29-2+b1 Debian:13.8/stable [amd64])
Conf libpango-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Conf libpangoft2-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Conf libpangocairo-1.0-0 (1.56.3-1 Debian:13.8/stable [amd64])
Conf librsvg2-2 (2.60.0+dfsg-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libshine3 (3.1.1-2+b2 Debian:13.8/stable [amd64])
Conf libsnappy1v5 (1.2.2-1 Debian:13.8/stable [amd64])
Conf libspeex1 (1.2.1-3 Debian:13.8/stable [amd64])
Conf libsvtav1enc2 (2.3.0+dfsg-1 Debian:13.8/stable [amd64])
Conf libgomp1 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libsoxr0 (0.1.3-4+b2 Debian:13.8/stable [amd64])
Conf libswresample5 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libtheoradec1 (1.2.0~alpha1+dfsg-6 Debian:13.8/stable [amd64])
Conf libogg0 (1.3.5-3+b2 Debian:13.8/stable [amd64])
Conf libtheoraenc1 (1.2.0~alpha1+dfsg-6 Debian:13.8/stable [amd64])
Conf libtwolame0 (0.4.0-2+b2 Debian:13.8/stable [amd64])
Conf libvorbis0a (1.3.7-3 Debian:13.8/stable [amd64])
Conf libvorbisenc2 (1.3.7-3 Debian:13.8/stable [amd64])
Conf libvpx9 (1.15.0-2.1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libwebpmux3 (1.5.0-0.1 Debian:13.8/stable [amd64])
Conf libx264-164 (2:0.164.3108+git31e19f9-2+b1 Debian:13.8/stable [amd64])
Conf libnuma1 (2.0.19-1 Debian:13.8/stable [amd64])
Conf libx265-215 (4.1-2 Debian:13.8/stable [amd64])
Conf libxvidcore4 (2:1.3.7-1+b2 Debian:13.8/stable [amd64])
Conf libzvbi-common (0.2.44-1 Debian:13.8/stable [all])
Conf libzvbi0t64 (0.2.44-1 Debian:13.8/stable [amd64])
Conf libavcodec61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libraw1394-11 (2.1.2-2+b2 Debian:13.8/stable [amd64])
Conf libavc1394-0 (0.5.4-5+b2 Debian:13.8/stable [amd64])
Conf libunibreak6 (6.1-3 Debian:13.8/stable [amd64])
Conf libass9 (1:0.17.3-1+deb13u1 Debian:13.8/stable [amd64])
Conf libudfread0 (1.1.2-1+b2 Debian:13.8/stable [amd64])
Conf libbluray2 (1:1.3.4-1+b2 Debian:13.8/stable [amd64])
Conf libchromaprint1 (1.5.1-7 Debian:13.8/stable [amd64])
Conf libdvdread8t64 (6.1.3-2 Debian:13.8/stable [amd64])
Conf libdvdnav4 (6.1.1-3+b1 Debian:13.8/stable [amd64])
Conf libgme0 (0.6.3-7+b2 Debian:13.8/stable [amd64])
Conf libmpg123-0t64 (1.32.10-1+deb13u1 Debian:13.8/stable [amd64])
Conf libvorbisfile3 (1.3.7-3 Debian:13.8/stable [amd64])
Conf libopenmpt0t64 (0.7.13-1+b1 Debian:13.8/stable [amd64])
Conf librabbitmq4 (0.15.0-1+deb13u2 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libcjson1 (1.7.18-3.1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libmbedcrypto16 (3.6.6-0.1~deb13u1 Debian:13.8/stable [amd64])
Conf librist4 (0.2.11+dfsg-1 Debian:13.8/stable [amd64])
Conf libsrt1.5-gnutls (1.5.4-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libssh-4 (0.11.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libnorm1t64 (1.5.9+dfsg-3.1+b2 Debian:13.8/stable [amd64])
Conf libpgm-5.3-0t64 (5.3.128~dfsg-2.1+b1 Debian:13.8/stable [amd64])
Conf libsodium23 (1.0.18-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libzmq5 (4.3.5-1+b3 Debian:13.8/stable [amd64])
Conf libavformat61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libbs2b0 (3.1.0+dfsg-8+b1 Debian:13.8/stable [amd64])
Conf libflite1 (2.2-7 Debian:13.8/stable [amd64])
Conf libserd-0-0 (0.32.4-1 Debian:13.8/stable [amd64])
Conf libzix-0-0 (0.6.2-1 Debian:13.8/stable [amd64])
Conf libsord-0-0 (0.16.18-1 Debian:13.8/stable [amd64])
Conf libsratom-0-0 (0.6.18-1 Debian:13.8/stable [amd64])
Conf liblilv-0-0 (0.24.26-1 Debian:13.8/stable [amd64])
Conf libmysofa1 (1.3.3+dfsg-1 Debian:13.8/stable [amd64])
Conf libvulkan1 (1.4.309.0-1 Debian:13.8/stable [amd64])
Conf libplacebo349 (7.349.0-3 Debian:13.8/stable [amd64])
Conf libblas3 (3.12.1-6 Debian:13.8/stable [amd64])
Conf libgfortran5 (14.2.0-19 Debian:13.8/stable [amd64])
Conf liblapack3 (3.12.1-6 Debian:13.8/stable [amd64])
Conf libasyncns0 (0.8-6+b5 Debian:13.8/stable [amd64])
Conf libflac14 (1.5.0+ds-2 Debian:13.8/stable [amd64])
Conf libsndfile1 (1.2.2-2+deb13u1 Debian:13.8/stable [amd64])
Conf libpulse0 (17.0+dfsg1-2+b1 Debian:13.8/stable [amd64])
Conf libsphinxbase3t64 (0.8+5prealpha+1-21+b1 Debian:13.8/stable [amd64])
Conf libpocketsphinx3 (0.8+5prealpha+1-15+b4 Debian:13.8/stable [amd64])
Conf libpostproc58 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libfftw3-double3 (3.3.10-2+b1 Debian:13.8/stable [amd64])
Conf libsamplerate0 (0.2.2-4+b2 Debian:13.8/stable [amd64])
Conf librubberband2 (3.3.0+dfsg-2+b3 Debian:13.8/stable [amd64])
Conf libswscale8 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libvidstab1.1 (1.1.0-2+b2 Debian:13.8/stable [amd64])
Conf libzimg2 (3.0.5+ds1-1+b2 Debian:13.8/stable [amd64])
Conf libavfilter10 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libcaca0 (0.99.beta20-5+deb13u1 Debian:13.8/stable [amd64])
Conf libcdio19t64 (2.2.0-4.1~deb13u1 Debian:13.8/stable [amd64])
Conf libcdio-cdda2t64 (10.2+2.0.2-1+b1 Debian:13.8/stable [amd64])
Conf libcdio-paranoia2t64 (10.2+2.0.2-1+b1 Debian:13.8/stable [amd64])
Conf libdc1394-25 (2.2.6-5 Debian:13.8/stable [amd64])
Conf libglvnd0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libxcb-glx0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxcb-present0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxcb-xfixes0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxxf86vm1 (1:1.1.4-1+b4 Debian:13.8/stable [amd64])
Conf libdrm-amdgpu1 (2.4.124-2 Debian:13.8/stable [amd64])
Conf libpciaccess0 (0.17-3+b3 Debian:13.8/stable [amd64])
Conf libdrm-intel1 (2.4.124-2 Debian:13.8/stable [amd64])
Conf libz3-4 (4.13.3-1 Debian:13.8/stable [amd64])
Conf libllvm19 (1:19.1.7-3+b1 Debian:13.8/stable [amd64])
Conf libsensors-config (1:3.6.2-2 Debian:13.8/stable [all])
Conf libsensors5 (1:3.6.2-2 Debian:13.8/stable [amd64])
Conf libxcb-randr0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxcb-sync1 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxshmfence1 (1.3.3-1 Debian:13.8/stable [amd64])
Conf mesa-libgallium (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libwayland-server0 (1.23.1-3 Debian:13.8/stable [amd64])
Conf libgbm1 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libgl1-mesa-dri (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libglx-mesa0 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libglx0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgl1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libiec61883-0 (1.2.0-7 Debian:13.8/stable [amd64])
Conf libjack-jackd2-0 (1.9.22~dfsg-4 Debian:13.8/stable [amd64])
Conf libopenal-data (1:1.24.2-1 Debian:13.8/stable [all])
Conf libopenal1 (1:1.24.2-1 Debian:13.8/stable [amd64])
Conf libwayland-client0 (1.23.1-3 Debian:13.8/stable [amd64])
Conf libdecor-0-0 (0.2.2-2 Debian:13.8/stable [amd64])
Conf libwayland-cursor0 (1.23.1-3 Debian:13.8/stable [amd64])
Conf libwayland-egl1 (1.23.1-3 Debian:13.8/stable [amd64])
Conf libxcursor1 (1:1.2.3-1 Debian:13.8/stable [amd64])
Conf libxi6 (2:1.8.2-1 Debian:13.8/stable [amd64])
Conf libxkbcommon0 (1.7.0-2 Debian:13.8/stable [amd64])
Conf libxrandr2 (2:1.5.4-1+b3 Debian:13.8/stable [amd64])
Conf x11-common (1:7.7+24+deb13u1 Debian:13.8/stable [all])
Conf libxss1 (1:1.2.3-1+b3 Debian:13.8/stable [amd64])
Conf libsdl2-2.0-0 (2.32.4+dfsg-1 Debian:13.8/stable [amd64])
Conf libxcb-shape0 (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libxv1 (2:1.0.11-1.1+b3 Debian:13.8/stable [amd64])
Conf libavdevice61 (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf ffmpeg (7:7.1.5-0+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libcc1-0 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libitm1 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libasan8 (14.2.0-19 Debian:13.8/stable [amd64])
Conf liblsan0 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libtsan2 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libubsan1 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libhwasan0 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libquadmath0 (14.2.0-19 Debian:13.8/stable [amd64])
Conf libgcc-14-dev (14.2.0-19 Debian:13.8/stable [amd64])
Conf gcc-14-x86-64-linux-gnu (14.2.0-19 Debian:13.8/stable [amd64])
Conf gcc-14 (14.2.0-19 Debian:13.8/stable [amd64])
Conf gcc-x86-64-linux-gnu (4:14.2.0-1 Debian:13.8/stable [amd64])
Conf gcc (4:14.2.0-1 Debian:13.8/stable [amd64])
Conf golang-1.24-src (1.24.4-1 Debian:13.8/stable [all])
Conf golang-1.24-go (1.24.4-1 Debian:13.8/stable [amd64])
Conf golang-src (2:1.24~2 Debian:13.8/stable [all])
Conf golang-go (2:1.24~2 Debian:13.8/stable [amd64])
Conf libc-dev-bin (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Conf linux-libc-dev (6.12.118-1 Debian-Security:13/stable-security [all])
Conf libcrypt-dev (1:4.4.38-1 Debian:13.8/stable [amd64])
Conf rpcsvc-proto (1.4.3-1 Debian:13.8/stable [amd64])
Conf libc6-dev (2.41-12+deb13u5 Debian:13.8/stable [amd64])
Conf libegl-mesa0 (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libegl1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf xorg-sgml-doctools (1:1.11-1.1 Debian:13.8/stable [all])
Conf x11proto-dev (2024.1-1 Debian:13.8/stable [all])
Conf libxau-dev (1:1.0.11-1 Debian:13.8/stable [amd64])
Conf libxdmcp-dev (1:1.1.5-1 Debian:13.8/stable [amd64])
Conf xtrans-dev (1.4.0-1 Debian:13.8/stable [all])
Conf libxcb1-dev (1.17.0-2+b1 Debian:13.8/stable [amd64])
Conf libx11-dev (2:1.8.12-1 Debian:13.8/stable [amd64])
Conf libglx-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libegl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libfontenc1 (1:1.1.8-1+b2 Debian:13.8/stable [amd64])
Conf libglvnd-core-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgles1 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgles2 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgles-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libopengl0 (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libopengl-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libglvnd-dev (1.7.0-1+b2 Debian:13.8/stable [amd64])
Conf libgl1-mesa-dev (25.0.7-2+deb13u1 Debian:13.8/stable [amd64])
Conf libice6 (2:1.1.1-1 Debian:13.8/stable [amd64])
Conf libpkgconf3 (1.8.1-4 Debian:13.8/stable [amd64])
Conf libsm6 (2:1.2.6-1 Debian:13.8/stable [amd64])
Conf libunwind8 (1.8.1-0.1 Debian:13.8/stable [amd64])
Conf libv4lconvert0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Conf libv4l-0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Conf libv4l2rds0t64 (1.30.1-1 Debian:13.8/stable [amd64])
Conf libxt6t64 (1:1.2.1-1.2+b2 Debian:13.8/stable [amd64])
Conf libxmu6 (2:1.1.3-3+b4 Debian:13.8/stable [amd64])
Conf libxpm4 (1:3.5.17-1+deb13u1 Debian:13.8/stable [amd64])
Conf libxaw7 (2:1.0.16-1 Debian:13.8/stable [amd64])
Conf libxrender-dev (1:0.9.12-1 Debian:13.8/stable [amd64])
Conf libxfixes-dev (1:6.0.0-2+b4 Debian:13.8/stable [amd64])
Conf libxcursor-dev (1:1.2.3-1 Debian:13.8/stable [amd64])
Conf libxext-dev (2:1.3.4-1+b3 Debian:13.8/stable [amd64])
Conf libxfont2 (1:2.0.6-1+deb13u1 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
Conf libxi-dev (2:1.8.2-1 Debian:13.8/stable [amd64])
Conf libxinerama1 (2:1.1.4-3+b4 Debian:13.8/stable [amd64])
Conf libxinerama-dev (2:1.1.4-3+b4 Debian:13.8/stable [amd64])
Conf libxkbfile1 (1:1.1.0-1+b4 Debian:13.8/stable [amd64])
Conf libxrandr-dev (2:1.5.4-1+b3 Debian:13.8/stable [amd64])
Conf libxxf86vm-dev (1:1.1.4-1+b4 Debian:13.8/stable [amd64])
Conf pkgconf-bin (1.8.1-4 Debian:13.8/stable [amd64])
Conf pkgconf (1.8.1-4 Debian:13.8/stable [amd64])
Conf pkg-config (1.8.1-4 Debian:13.8/stable [amd64])
Conf v4l-utils (1.30.1-1 Debian:13.8/stable [amd64])
Conf x11-xkb-utils (7.7+9 Debian:13.8/stable [amd64])
Conf xserver-common (2:21.1.16-1.3+deb13u4 Debian:13.8/stable, Debian-Security:13/stable-security [all])
Conf xvfb (2:21.1.16-1.3+deb13u4 Debian:13.8/stable, Debian-Security:13/stable-security [amd64])
```

## Minimal install retry

Refreshed plan:259new,4upgrades,0removals. Upgrades libc6/libc-bin/libc-l10n/locales u4→u5 required by available libc6-dev; no networking package/service upgrade.

```sh
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -y --no-install-recommends install golang-go gcc libc6-dev pkg-config libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev ffmpeg v4l-utils xvfb xauth libgl1-mesa-dri
```

```text
Reading package lists...
Building dependency tree...
Reading state information...
xauth is already the newest version (1:1.1.2-1.1).
xauth set to manually installed.
The following additional packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu fontconfig fontconfig-config
  fonts-dejavu-core fonts-dejavu-mono gcc-14 gcc-14-x86-64-linux-gnu
  gcc-x86-64-linux-gnu golang-1.24-go golang-1.24-src golang-src libaom3
  libasan8 libass9 libasyncns0 libavc1394-0 libavcodec61 libavdevice61
  libavfilter10 libavformat61 libavutil59 libbinutils libblas3 libbluray2
  libbs2b0 libc-bin libc-dev-bin libc-l10n libc6 libcaca0 libcairo-gobject2
  libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64 libcdio19t64
  libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev libctf-nobfd0 libctf0
  libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0 libdeflate0 libdrm-amdgpu1
  libdrm-common libdrm-intel1 libdrm2 libdvdnav4 libdvdread8t64 libegl-dev
  libegl-mesa0 libegl1 libfftw3-double3 libflac14 libflite1 libfontconfig1
  libfontenc1 libfribidi0 libgbm1 libgcc-14-dev libgdk-pixbuf-2.0-0
  libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1 libgles-dev libgles1
  libgles2 libglvnd-core-dev libglvnd-dev libglvnd0 libglx-dev libglx-mesa0
  libglx0 libgme0 libgomp1 libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b
  libhwasan0 libhwy1t64 libice6 libiec61883-0 libisl23 libitm1
  libjack-jackd2-0 libjbig0 libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2
  liblerc4 liblilv-0-0 libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3
  libmpfr6 libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0
  libopenal-data libopenal1 libopengl-dev libopengl0 libopenjp2-7
  libopenmpt0t64 libopus0 libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0
  libpciaccess0 libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349
  libpocketsphinx3 libpostproc58 libpulse0 libquadmath0 librabbitmq4
  librav1e0.7 libraw1394-11 librist4 librsvg2-2 librubberband2 libsamplerate0
  libsdl2-2.0-0 libsensors-config libsensors5 libserd-0-0 libsframe1
  libsharpyuv0 libshine3 libsm6 libsnappy1v5 libsndfile1 libsodium23
  libsord-0-0 libsoxr0 libspeex1 libsphinxbase3t64 libsratom-0-0
  libsrt1.5-gnutls libssh-4 libsvtav1enc2 libswresample5 libswscale8
  libthai-data libthai0 libtheoradec1 libtheoraenc1 libtiff6 libtsan2
  libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8 libv4l-0t64
  libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2 libvdpau1
  libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2 libvpx9
  libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-xcb1 libx264-164 libx265-215
  libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0 libxcb-randr0
  libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1 libxcb-xfixes0
  libxcb1-dev libxcursor1 libxdmcp-dev libxext-dev libxfixes-dev libxfixes3
  libxfont2 libxi6 libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1 libxt6t64 libxv1
  libxvidcore4 libxxf86vm1 libz3-4 libzimg2 libzix-0-0 libzmq5 libzvbi-common
  libzvbi0t64 linux-libc-dev locales mesa-libgallium ocl-icd-libopencl1
  pkgconf pkgconf-bin rpcsvc-proto x11-common x11-xkb-utils x11proto-dev
  xorg-sgml-doctools xserver-common xtrans-dev
Suggested packages:
  binutils-doc gprofng-gui binutils-gold cpp-doc gcc-14-locales cpp-14-doc
  ffmpeg-doc gcc-multilib make manpages-dev autoconf automake libtool flex
  bison gdb gcc-doc gcc-14-multilib gcc-14-doc gdb-x86-64-linux-gnu bzr | brz
  mercurial subversion libcuda1 libnvcuvid1 libnvidia-encode1 libbluray-bdj
  libc-devtools glibc-doc libdvdcss2 libfftw3-bin libfftw3-dev jackd2
  liblcms2-utils libportaudio2 libsndio7.0 opus-tools pulseaudio
  libraw1394-doc librsvg2-bin xdg-utils lm-sensors serdi sordi speex
  libx11-doc libxcb-doc libxext-doc opencl-icd
Recommended packages:
  g++ libaacs0 manpages-dev default-libdecor-0-plugin-1 | libdecor-0-plugin-1
  libgdk-pixbuf2.0-bin pocketsphinx-en-us librsvg2-common va-driver-all
  | va-driver vdpau-driver-all | vdpau-driver mesa-vulkan-drivers | vulkan-icd
  xfonts-base
The following NEW packages will be installed:
  binutils binutils-common binutils-x86-64-linux-gnu cpp cpp-14
  cpp-14-x86-64-linux-gnu cpp-x86-64-linux-gnu ffmpeg fontconfig
  fontconfig-config fonts-dejavu-core fonts-dejavu-mono gcc gcc-14
  gcc-14-x86-64-linux-gnu gcc-x86-64-linux-gnu golang-1.24-go golang-1.24-src
  golang-go golang-src libaom3 libasan8 libass9 libasyncns0 libavc1394-0
  libavcodec61 libavdevice61 libavfilter10 libavformat61 libavutil59
  libbinutils libblas3 libbluray2 libbs2b0 libc-dev-bin libc6-dev libcaca0
  libcairo-gobject2 libcairo2 libcc1-0 libcdio-cdda2t64 libcdio-paranoia2t64
  libcdio19t64 libchromaprint1 libcjson1 libcodec2-1.2 libcrypt-dev
  libctf-nobfd0 libctf0 libdatrie1 libdav1d7 libdc1394-25 libdecor-0-0
  libdeflate0 libdrm-amdgpu1 libdrm-common libdrm-intel1 libdrm2 libdvdnav4
  libdvdread8t64 libegl-dev libegl-mesa0 libegl1 libfftw3-double3 libflac14
  libflite1 libfontconfig1 libfontenc1 libfribidi0 libgbm1 libgcc-14-dev
  libgdk-pixbuf-2.0-0 libgdk-pixbuf2.0-common libgfortran5 libgl-dev libgl1
  libgl1-mesa-dev libgl1-mesa-dri libgles-dev libgles1 libgles2
  libglvnd-core-dev libglvnd-dev libglvnd0 libglx-dev libglx-mesa0 libglx0
  libgme0 libgomp1 libgprofng0 libgraphite2-3 libgsm1 libharfbuzz0b libhwasan0
  libhwy1t64 libice6 libiec61883-0 libisl23 libitm1 libjack-jackd2-0 libjbig0
  libjpeg62-turbo libjxl0.11 liblapack3 liblcms2-2 liblerc4 liblilv-0-0
  libllvm19 liblsan0 libmbedcrypto16 libmp3lame0 libmpc3 libmpfr6
  libmpg123-0t64 libmysofa1 libnorm1t64 libnuma1 libogg0 libopenal-data
  libopenal1 libopengl-dev libopengl0 libopenjp2-7 libopenmpt0t64 libopus0
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 libpciaccess0
  libpgm-5.3-0t64 libpixman-1-0 libpkgconf3 libplacebo349 libpocketsphinx3
  libpostproc58 libpulse0 libquadmath0 librabbitmq4 librav1e0.7 libraw1394-11
  librist4 librsvg2-2 librubberband2 libsamplerate0 libsdl2-2.0-0
  libsensors-config libsensors5 libserd-0-0 libsframe1 libsharpyuv0 libshine3
  libsm6 libsnappy1v5 libsndfile1 libsodium23 libsord-0-0 libsoxr0 libspeex1
  libsphinxbase3t64 libsratom-0-0 libsrt1.5-gnutls libssh-4 libsvtav1enc2
  libswresample5 libswscale8 libthai-data libthai0 libtheoradec1 libtheoraenc1
  libtiff6 libtsan2 libtwolame0 libubsan1 libudfread0 libunibreak6 libunwind8
  libv4l-0t64 libv4l2rds0t64 libv4lconvert0t64 libva-drm2 libva-x11-2 libva2
  libvdpau1 libvidstab1.1 libvorbis0a libvorbisenc2 libvorbisfile3 libvpl2
  libvpx9 libvulkan1 libwayland-client0 libwayland-cursor0 libwayland-egl1
  libwayland-server0 libwebp7 libwebpmux3 libx11-dev libx11-xcb1 libx264-164
  libx265-215 libxau-dev libxaw7 libxcb-dri3-0 libxcb-glx0 libxcb-present0
  libxcb-randr0 libxcb-render0 libxcb-shape0 libxcb-shm0 libxcb-sync1
  libxcb-xfixes0 libxcb1-dev libxcursor-dev libxcursor1 libxdmcp-dev
  libxext-dev libxfixes-dev libxfixes3 libxfont2 libxi-dev libxi6
  libxinerama-dev libxinerama1 libxkbcommon0 libxkbfile1 libxmu6 libxpm4
  libxrandr-dev libxrandr2 libxrender-dev libxrender1 libxshmfence1 libxss1
  libxt6t64 libxv1 libxvidcore4 libxxf86vm-dev libxxf86vm1 libz3-4 libzimg2
  libzix-0-0 libzmq5 libzvbi-common libzvbi0t64 linux-libc-dev mesa-libgallium
  ocl-icd-libopencl1 pkg-config pkgconf pkgconf-bin rpcsvc-proto v4l-utils
  x11-common x11-xkb-utils x11proto-dev xorg-sgml-doctools xserver-common
  xtrans-dev xvfb
The following packages will be upgraded:
  libc-bin libc-l10n libc6 locales
4 upgraded, 259 newly installed, 0 to remove and 48 not upgraded.
Need to get 16.2 MB/248 MB of archives.
After this operation, 924 MB of additional disk space will be used.
Get:1 http://deb.debian.org/debian trixie/main amd64 libc6 amd64 2.41-12+deb13u5 [2850 kB]
Get:2 http://security.debian.org/debian-security trixie-security/main amd64 linux-libc-dev all 6.12.118-1 [3102 kB]
Get:3 http://deb.debian.org/debian trixie/main amd64 libc-bin amd64 2.41-12+deb13u5 [639 kB]
Get:4 http://deb.debian.org/debian trixie/main amd64 libc-l10n all 2.41-12+deb13u5 [742 kB]
Get:5 http://deb.debian.org/debian trixie/main amd64 locales all 2.41-12+deb13u5 [3930 kB]
Get:6 http://deb.debian.org/debian trixie/main amd64 libjxl0.11 amd64 0.11.2-0.1~deb13u3 [1133 kB]
Get:7 http://deb.debian.org/debian trixie/main amd64 librsvg2-2 amd64 2.60.0+dfsg-1+deb13u1 [1795 kB]
Get:8 http://deb.debian.org/debian trixie/main amd64 libc-dev-bin amd64 2.41-12+deb13u5 [60.5 kB]
Get:9 http://deb.debian.org/debian trixie/main amd64 libc6-dev amd64 2.41-12+deb13u5 [1991 kB]
apt-listchanges: Reading changelogs...
Preconfiguring packages ...
Fetched 16.2 MB in 7s (2350 kB/s)
(Reading database ... (Reading database ... 5%(Reading database ... 10%(Reading database ... 15%(Reading database ... 20%(Reading database ... 25%(Reading database ... 30%(Reading database ... 35%(Reading database ... 40%(Reading database ... 45%(Reading database ... 50%(Reading database ... 55%(Reading database ... 60%(Reading database ... 65%(Reading database ... 70%(Reading database ... 75%(Reading database ... 80%(Reading database ... 85%(Reading database ... 90%(Reading database ... 95%(Reading database ... 100%(Reading database ... 34693 files and directories currently installed.)
Preparing to unpack .../libc6_2.41-12+deb13u5_amd64.deb ...
Unpacking libc6:amd64 (2.41-12+deb13u5) over (2.41-12+deb13u4) ...
Setting up libc6:amd64 (2.41-12+deb13u5) ...
(Reading database ... (Reading database ... 5%(Reading database ... 10%(Reading database ... 15%(Reading database ... 20%(Reading database ... 25%(Reading database ... 30%(Reading database ... 35%(Reading database ... 40%(Reading database ... 45%(Reading database ... 50%(Reading database ... 55%(Reading database ... 60%(Reading database ... 65%(Reading database ... 70%(Reading database ... 75%(Reading database ... 80%(Reading database ... 85%(Reading database ... 90%(Reading database ... 95%(Reading database ... 100%(Reading database ... 34693 files and directories currently installed.)
Preparing to unpack .../libc-bin_2.41-12+deb13u5_amd64.deb ...
Unpacking libc-bin (2.41-12+deb13u5) over (2.41-12+deb13u4) ...
Setting up libc-bin (2.41-12+deb13u5) ...
(Reading database ... (Reading database ... 5%(Reading database ... 10%(Reading database ... 15%(Reading database ... 20%(Reading database ... 25%(Reading database ... 30%(Reading database ... 35%(Reading database ... 40%(Reading database ... 45%(Reading database ... 50%(Reading database ... 55%(Reading database ... 60%(Reading database ... 65%(Reading database ... 70%(Reading database ... 75%(Reading database ... 80%(Reading database ... 85%(Reading database ... 90%(Reading database ... 95%(Reading database ... 100%(Reading database ... 34693 files and directories currently installed.)
Preparing to unpack .../000-libc-l10n_2.41-12+deb13u5_all.deb ...
Unpacking libc-l10n (2.41-12+deb13u5) over (2.41-12+deb13u4) ...
Preparing to unpack .../001-locales_2.41-12+deb13u5_all.deb ...
Unpacking locales (2.41-12+deb13u5) over (2.41-12+deb13u4) ...
Selecting previously unselected package libsframe1:amd64.
Preparing to unpack .../002-libsframe1_2.44-3_amd64.deb ...
Unpacking libsframe1:amd64 (2.44-3) ...
Selecting previously unselected package binutils-common:amd64.
Preparing to unpack .../003-binutils-common_2.44-3_amd64.deb ...
Unpacking binutils-common:amd64 (2.44-3) ...
Selecting previously unselected package libbinutils:amd64.
Preparing to unpack .../004-libbinutils_2.44-3_amd64.deb ...
Unpacking libbinutils:amd64 (2.44-3) ...
Selecting previously unselected package libgprofng0:amd64.
Preparing to unpack .../005-libgprofng0_2.44-3_amd64.deb ...
Unpacking libgprofng0:amd64 (2.44-3) ...
Selecting previously unselected package libctf-nobfd0:amd64.
Preparing to unpack .../006-libctf-nobfd0_2.44-3_amd64.deb ...
Unpacking libctf-nobfd0:amd64 (2.44-3) ...
Selecting previously unselected package libctf0:amd64.
Preparing to unpack .../007-libctf0_2.44-3_amd64.deb ...
Unpacking libctf0:amd64 (2.44-3) ...
Selecting previously unselected package binutils-x86-64-linux-gnu.
Preparing to unpack .../008-binutils-x86-64-linux-gnu_2.44-3_amd64.deb ...
Unpacking binutils-x86-64-linux-gnu (2.44-3) ...
Selecting previously unselected package binutils.
Preparing to unpack .../009-binutils_2.44-3_amd64.deb ...
Unpacking binutils (2.44-3) ...
Selecting previously unselected package libisl23:amd64.
Preparing to unpack .../010-libisl23_0.27-1_amd64.deb ...
Unpacking libisl23:amd64 (0.27-1) ...
Selecting previously unselected package libmpfr6:amd64.
Preparing to unpack .../011-libmpfr6_4.2.2-1_amd64.deb ...
Unpacking libmpfr6:amd64 (4.2.2-1) ...
Selecting previously unselected package libmpc3:amd64.
Preparing to unpack .../012-libmpc3_1.3.1-1+b3_amd64.deb ...
Unpacking libmpc3:amd64 (1.3.1-1+b3) ...
Selecting previously unselected package cpp-14-x86-64-linux-gnu.
Preparing to unpack .../013-cpp-14-x86-64-linux-gnu_14.2.0-19_amd64.deb ...
Unpacking cpp-14-x86-64-linux-gnu (14.2.0-19) ...
Selecting previously unselected package cpp-14.
Preparing to unpack .../014-cpp-14_14.2.0-19_amd64.deb ...
Unpacking cpp-14 (14.2.0-19) ...
Selecting previously unselected package cpp-x86-64-linux-gnu.
Preparing to unpack .../015-cpp-x86-64-linux-gnu_4%3a14.2.0-1_amd64.deb ...
Unpacking cpp-x86-64-linux-gnu (4:14.2.0-1) ...
Selecting previously unselected package cpp.
Preparing to unpack .../016-cpp_4%3a14.2.0-1_amd64.deb ...
Unpacking cpp (4:14.2.0-1) ...
Selecting previously unselected package libaom3:amd64.
Preparing to unpack .../017-libaom3_3.12.1-1+deb13u1_amd64.deb ...
Unpacking libaom3:amd64 (3.12.1-1+deb13u1) ...
Selecting previously unselected package libdrm-common.
Preparing to unpack .../018-libdrm-common_2.4.124-2_all.deb ...
Unpacking libdrm-common (2.4.124-2) ...
Selecting previously unselected package libdrm2:amd64.
Preparing to unpack .../019-libdrm2_2.4.124-2_amd64.deb ...
Unpacking libdrm2:amd64 (2.4.124-2) ...
Selecting previously unselected package libva2:amd64.
Preparing to unpack .../020-libva2_2.22.0-3_amd64.deb ...
Unpacking libva2:amd64 (2.22.0-3) ...
Selecting previously unselected package libva-drm2:amd64.
Preparing to unpack .../021-libva-drm2_2.22.0-3_amd64.deb ...
Unpacking libva-drm2:amd64 (2.22.0-3) ...
Selecting previously unselected package libx11-xcb1:amd64.
Preparing to unpack .../022-libx11-xcb1_2%3a1.8.12-1_amd64.deb ...
Unpacking libx11-xcb1:amd64 (2:1.8.12-1) ...
Selecting previously unselected package libxcb-dri3-0:amd64.
Preparing to unpack .../023-libxcb-dri3-0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-dri3-0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxfixes3:amd64.
Preparing to unpack .../024-libxfixes3_1%3a6.0.0-2+b4_amd64.deb ...
Unpacking libxfixes3:amd64 (1:6.0.0-2+b4) ...
Selecting previously unselected package libva-x11-2:amd64.
Preparing to unpack .../025-libva-x11-2_2.22.0-3_amd64.deb ...
Unpacking libva-x11-2:amd64 (2.22.0-3) ...
Selecting previously unselected package libvdpau1:amd64.
Preparing to unpack .../026-libvdpau1_1.5-3+b1_amd64.deb ...
Unpacking libvdpau1:amd64 (1.5-3+b1) ...
Selecting previously unselected package libvpl2.
Preparing to unpack .../027-libvpl2_1%3a2.14.0-1+b1_amd64.deb ...
Unpacking libvpl2 (1:2.14.0-1+b1) ...
Selecting previously unselected package ocl-icd-libopencl1:amd64.
Preparing to unpack .../028-ocl-icd-libopencl1_2.3.3-1_amd64.deb ...
Unpacking ocl-icd-libopencl1:amd64 (2.3.3-1) ...
Selecting previously unselected package libavutil59:amd64.
Preparing to unpack .../029-libavutil59_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libavutil59:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package fonts-dejavu-mono.
Preparing to unpack .../030-fonts-dejavu-mono_2.37-8_all.deb ...
Unpacking fonts-dejavu-mono (2.37-8) ...
Selecting previously unselected package fonts-dejavu-core.
Preparing to unpack .../031-fonts-dejavu-core_2.37-8_all.deb ...
Unpacking fonts-dejavu-core (2.37-8) ...
Selecting previously unselected package fontconfig-config.
Preparing to unpack .../032-fontconfig-config_2.15.0-2.3_amd64.deb ...
Unpacking fontconfig-config (2.15.0-2.3) ...
Selecting previously unselected package libfontconfig1:amd64.
Preparing to unpack .../033-libfontconfig1_2.15.0-2.3_amd64.deb ...
Unpacking libfontconfig1:amd64 (2.15.0-2.3) ...
Selecting previously unselected package libpixman-1-0:amd64.
Preparing to unpack .../034-libpixman-1-0_0.44.0-3_amd64.deb ...
Unpacking libpixman-1-0:amd64 (0.44.0-3) ...
Selecting previously unselected package libxcb-render0:amd64.
Preparing to unpack .../035-libxcb-render0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-render0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxcb-shm0:amd64.
Preparing to unpack .../036-libxcb-shm0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-shm0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxrender1:amd64.
Preparing to unpack .../037-libxrender1_1%3a0.9.12-1_amd64.deb ...
Unpacking libxrender1:amd64 (1:0.9.12-1) ...
Selecting previously unselected package libcairo2:amd64.
Preparing to unpack .../038-libcairo2_1.18.4-1+b1_amd64.deb ...
Unpacking libcairo2:amd64 (1.18.4-1+b1) ...
Selecting previously unselected package libcodec2-1.2:amd64.
Preparing to unpack .../039-libcodec2-1.2_1.2.0-3_amd64.deb ...
Unpacking libcodec2-1.2:amd64 (1.2.0-3) ...
Selecting previously unselected package libdav1d7:amd64.
Preparing to unpack .../040-libdav1d7_1.5.1-1_amd64.deb ...
Unpacking libdav1d7:amd64 (1.5.1-1) ...
Selecting previously unselected package libgsm1:amd64.
Preparing to unpack .../041-libgsm1_1.0.22-1+b2_amd64.deb ...
Unpacking libgsm1:amd64 (1.0.22-1+b2) ...
Selecting previously unselected package libhwy1t64:amd64.
Preparing to unpack .../042-libhwy1t64_1.2.0-2+b2_amd64.deb ...
Unpacking libhwy1t64:amd64 (1.2.0-2+b2) ...
Selecting previously unselected package liblcms2-2:amd64.
Preparing to unpack .../043-liblcms2-2_2.16-2+deb13u2_amd64.deb ...
Unpacking liblcms2-2:amd64 (2.16-2+deb13u2) ...
Selecting previously unselected package libjxl0.11:amd64.
Preparing to unpack .../044-libjxl0.11_0.11.2-0.1~deb13u3_amd64.deb ...
Unpacking libjxl0.11:amd64 (0.11.2-0.1~deb13u3) ...
Selecting previously unselected package libmp3lame0:amd64.
Preparing to unpack .../045-libmp3lame0_3.100-6+b3_amd64.deb ...
Unpacking libmp3lame0:amd64 (3.100-6+b3) ...
Selecting previously unselected package libopenjp2-7:amd64.
Preparing to unpack .../046-libopenjp2-7_2.5.3-2.1~deb13u2_amd64.deb ...
Unpacking libopenjp2-7:amd64 (2.5.3-2.1~deb13u2) ...
Selecting previously unselected package libopus0:amd64.
Preparing to unpack .../047-libopus0_1.5.2-2_amd64.deb ...
Unpacking libopus0:amd64 (1.5.2-2) ...
Selecting previously unselected package librav1e0.7:amd64.
Preparing to unpack .../048-librav1e0.7_0.7.1-9+b2_amd64.deb ...
Unpacking librav1e0.7:amd64 (0.7.1-9+b2) ...
Selecting previously unselected package libcairo-gobject2:amd64.
Preparing to unpack .../049-libcairo-gobject2_1.18.4-1+b1_amd64.deb ...
Unpacking libcairo-gobject2:amd64 (1.18.4-1+b1) ...
Selecting previously unselected package libgdk-pixbuf2.0-common.
Preparing to unpack .../050-libgdk-pixbuf2.0-common_2.42.12+dfsg-4+deb13u1_all.deb ...
Unpacking libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1) ...
Selecting previously unselected package libjpeg62-turbo:amd64.
Preparing to unpack .../051-libjpeg62-turbo_1%3a2.1.5-4_amd64.deb ...
Unpacking libjpeg62-turbo:amd64 (1:2.1.5-4) ...
Selecting previously unselected package libdeflate0:amd64.
Preparing to unpack .../052-libdeflate0_1.23-2_amd64.deb ...
Unpacking libdeflate0:amd64 (1.23-2) ...
Selecting previously unselected package libjbig0:amd64.
Preparing to unpack .../053-libjbig0_2.1-6.1+b2_amd64.deb ...
Unpacking libjbig0:amd64 (2.1-6.1+b2) ...
Selecting previously unselected package liblerc4:amd64.
Preparing to unpack .../054-liblerc4_4.0.0+ds-5_amd64.deb ...
Unpacking liblerc4:amd64 (4.0.0+ds-5) ...
Selecting previously unselected package libsharpyuv0:amd64.
Preparing to unpack .../055-libsharpyuv0_1.5.0-0.1_amd64.deb ...
Unpacking libsharpyuv0:amd64 (1.5.0-0.1) ...
Selecting previously unselected package libwebp7:amd64.
Preparing to unpack .../056-libwebp7_1.5.0-0.1_amd64.deb ...
Unpacking libwebp7:amd64 (1.5.0-0.1) ...
Selecting previously unselected package libtiff6:amd64.
Preparing to unpack .../057-libtiff6_4.7.0-3+deb13u3_amd64.deb ...
Unpacking libtiff6:amd64 (4.7.0-3+deb13u3) ...
Selecting previously unselected package libgdk-pixbuf-2.0-0:amd64.
Preparing to unpack .../058-libgdk-pixbuf-2.0-0_2.42.12+dfsg-4+deb13u1_amd64.deb ...
Unpacking libgdk-pixbuf-2.0-0:amd64 (2.42.12+dfsg-4+deb13u1) ...
Selecting previously unselected package fontconfig.
Preparing to unpack .../059-fontconfig_2.15.0-2.3_amd64.deb ...
Unpacking fontconfig (2.15.0-2.3) ...
Selecting previously unselected package libfribidi0:amd64.
Preparing to unpack .../060-libfribidi0_1.0.16-1_amd64.deb ...
Unpacking libfribidi0:amd64 (1.0.16-1) ...
Selecting previously unselected package libgraphite2-3:amd64.
Preparing to unpack .../061-libgraphite2-3_1.3.14-2+deb13u1_amd64.deb ...
Unpacking libgraphite2-3:amd64 (1.3.14-2+deb13u1) ...
Selecting previously unselected package libharfbuzz0b:amd64.
Preparing to unpack .../062-libharfbuzz0b_10.2.0-1+deb13u1_amd64.deb ...
Unpacking libharfbuzz0b:amd64 (10.2.0-1+deb13u1) ...
Selecting previously unselected package libthai-data.
Preparing to unpack .../063-libthai-data_0.1.29-2_all.deb ...
Unpacking libthai-data (0.1.29-2) ...
Selecting previously unselected package libdatrie1:amd64.
Preparing to unpack .../064-libdatrie1_0.2.13-3+b1_amd64.deb ...
Unpacking libdatrie1:amd64 (0.2.13-3+b1) ...
Selecting previously unselected package libthai0:amd64.
Preparing to unpack .../065-libthai0_0.1.29-2+b1_amd64.deb ...
Unpacking libthai0:amd64 (0.1.29-2+b1) ...
Selecting previously unselected package libpango-1.0-0:amd64.
Preparing to unpack .../066-libpango-1.0-0_1.56.3-1_amd64.deb ...
Unpacking libpango-1.0-0:amd64 (1.56.3-1) ...
Selecting previously unselected package libpangoft2-1.0-0:amd64.
Preparing to unpack .../067-libpangoft2-1.0-0_1.56.3-1_amd64.deb ...
Unpacking libpangoft2-1.0-0:amd64 (1.56.3-1) ...
Selecting previously unselected package libpangocairo-1.0-0:amd64.
Preparing to unpack .../068-libpangocairo-1.0-0_1.56.3-1_amd64.deb ...
Unpacking libpangocairo-1.0-0:amd64 (1.56.3-1) ...
Selecting previously unselected package librsvg2-2:amd64.
Preparing to unpack .../069-librsvg2-2_2.60.0+dfsg-1+deb13u1_amd64.deb ...
Unpacking librsvg2-2:amd64 (2.60.0+dfsg-1+deb13u1) ...
Selecting previously unselected package libshine3:amd64.
Preparing to unpack .../070-libshine3_3.1.1-2+b2_amd64.deb ...
Unpacking libshine3:amd64 (3.1.1-2+b2) ...
Selecting previously unselected package libsnappy1v5:amd64.
Preparing to unpack .../071-libsnappy1v5_1.2.2-1_amd64.deb ...
Unpacking libsnappy1v5:amd64 (1.2.2-1) ...
Selecting previously unselected package libspeex1:amd64.
Preparing to unpack .../072-libspeex1_1.2.1-3_amd64.deb ...
Unpacking libspeex1:amd64 (1.2.1-3) ...
Selecting previously unselected package libsvtav1enc2:amd64.
Preparing to unpack .../073-libsvtav1enc2_2.3.0+dfsg-1_amd64.deb ...
Unpacking libsvtav1enc2:amd64 (2.3.0+dfsg-1) ...
Selecting previously unselected package libgomp1:amd64.
Preparing to unpack .../074-libgomp1_14.2.0-19_amd64.deb ...
Unpacking libgomp1:amd64 (14.2.0-19) ...
Selecting previously unselected package libsoxr0:amd64.
Preparing to unpack .../075-libsoxr0_0.1.3-4+b2_amd64.deb ...
Unpacking libsoxr0:amd64 (0.1.3-4+b2) ...
Selecting previously unselected package libswresample5:amd64.
Preparing to unpack .../076-libswresample5_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libswresample5:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libtheoradec1:amd64.
Preparing to unpack .../077-libtheoradec1_1.2.0~alpha1+dfsg-6_amd64.deb ...
Unpacking libtheoradec1:amd64 (1.2.0~alpha1+dfsg-6) ...
Selecting previously unselected package libogg0:amd64.
Preparing to unpack .../078-libogg0_1.3.5-3+b2_amd64.deb ...
Unpacking libogg0:amd64 (1.3.5-3+b2) ...
Selecting previously unselected package libtheoraenc1:amd64.
Preparing to unpack .../079-libtheoraenc1_1.2.0~alpha1+dfsg-6_amd64.deb ...
Unpacking libtheoraenc1:amd64 (1.2.0~alpha1+dfsg-6) ...
Selecting previously unselected package libtwolame0:amd64.
Preparing to unpack .../080-libtwolame0_0.4.0-2+b2_amd64.deb ...
Unpacking libtwolame0:amd64 (0.4.0-2+b2) ...
Selecting previously unselected package libvorbis0a:amd64.
Preparing to unpack .../081-libvorbis0a_1.3.7-3_amd64.deb ...
Unpacking libvorbis0a:amd64 (1.3.7-3) ...
Selecting previously unselected package libvorbisenc2:amd64.
Preparing to unpack .../082-libvorbisenc2_1.3.7-3_amd64.deb ...
Unpacking libvorbisenc2:amd64 (1.3.7-3) ...
Selecting previously unselected package libvpx9:amd64.
Preparing to unpack .../083-libvpx9_1.15.0-2.1+deb13u1_amd64.deb ...
Unpacking libvpx9:amd64 (1.15.0-2.1+deb13u1) ...
Selecting previously unselected package libwebpmux3:amd64.
Preparing to unpack .../084-libwebpmux3_1.5.0-0.1_amd64.deb ...
Unpacking libwebpmux3:amd64 (1.5.0-0.1) ...
Selecting previously unselected package libx264-164:amd64.
Preparing to unpack .../085-libx264-164_2%3a0.164.3108+git31e19f9-2+b1_amd64.deb ...
Unpacking libx264-164:amd64 (2:0.164.3108+git31e19f9-2+b1) ...
Selecting previously unselected package libnuma1:amd64.
Preparing to unpack .../086-libnuma1_2.0.19-1_amd64.deb ...
Unpacking libnuma1:amd64 (2.0.19-1) ...
Selecting previously unselected package libx265-215:amd64.
Preparing to unpack .../087-libx265-215_4.1-2_amd64.deb ...
Unpacking libx265-215:amd64 (4.1-2) ...
Selecting previously unselected package libxvidcore4:amd64.
Preparing to unpack .../088-libxvidcore4_2%3a1.3.7-1+b2_amd64.deb ...
Unpacking libxvidcore4:amd64 (2:1.3.7-1+b2) ...
Selecting previously unselected package libzvbi-common.
Preparing to unpack .../089-libzvbi-common_0.2.44-1_all.deb ...
Unpacking libzvbi-common (0.2.44-1) ...
Selecting previously unselected package libzvbi0t64:amd64.
Preparing to unpack .../090-libzvbi0t64_0.2.44-1_amd64.deb ...
Unpacking libzvbi0t64:amd64 (0.2.44-1) ...
Selecting previously unselected package libavcodec61:amd64.
Preparing to unpack .../091-libavcodec61_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libavcodec61:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libraw1394-11:amd64.
Preparing to unpack .../092-libraw1394-11_2.1.2-2+b2_amd64.deb ...
Unpacking libraw1394-11:amd64 (2.1.2-2+b2) ...
Selecting previously unselected package libavc1394-0:amd64.
Preparing to unpack .../093-libavc1394-0_0.5.4-5+b2_amd64.deb ...
Unpacking libavc1394-0:amd64 (0.5.4-5+b2) ...
Selecting previously unselected package libunibreak6:amd64.
Preparing to unpack .../094-libunibreak6_6.1-3_amd64.deb ...
Unpacking libunibreak6:amd64 (6.1-3) ...
Selecting previously unselected package libass9:amd64.
Preparing to unpack .../095-libass9_1%3a0.17.3-1+deb13u1_amd64.deb ...
Unpacking libass9:amd64 (1:0.17.3-1+deb13u1) ...
Selecting previously unselected package libudfread0:amd64.
Preparing to unpack .../096-libudfread0_1.1.2-1+b2_amd64.deb ...
Unpacking libudfread0:amd64 (1.1.2-1+b2) ...
Selecting previously unselected package libbluray2:amd64.
Preparing to unpack .../097-libbluray2_1%3a1.3.4-1+b2_amd64.deb ...
Unpacking libbluray2:amd64 (1:1.3.4-1+b2) ...
Selecting previously unselected package libchromaprint1:amd64.
Preparing to unpack .../098-libchromaprint1_1.5.1-7_amd64.deb ...
Unpacking libchromaprint1:amd64 (1.5.1-7) ...
Selecting previously unselected package libdvdread8t64:amd64.
Preparing to unpack .../099-libdvdread8t64_6.1.3-2_amd64.deb ...
Unpacking libdvdread8t64:amd64 (6.1.3-2) ...
Selecting previously unselected package libdvdnav4:amd64.
Preparing to unpack .../100-libdvdnav4_6.1.1-3+b1_amd64.deb ...
Unpacking libdvdnav4:amd64 (6.1.1-3+b1) ...
Selecting previously unselected package libgme0:amd64.
Preparing to unpack .../101-libgme0_0.6.3-7+b2_amd64.deb ...
Unpacking libgme0:amd64 (0.6.3-7+b2) ...
Selecting previously unselected package libmpg123-0t64:amd64.
Preparing to unpack .../102-libmpg123-0t64_1.32.10-1+deb13u1_amd64.deb ...
Unpacking libmpg123-0t64:amd64 (1.32.10-1+deb13u1) ...
Selecting previously unselected package libvorbisfile3:amd64.
Preparing to unpack .../103-libvorbisfile3_1.3.7-3_amd64.deb ...
Unpacking libvorbisfile3:amd64 (1.3.7-3) ...
Selecting previously unselected package libopenmpt0t64:amd64.
Preparing to unpack .../104-libopenmpt0t64_0.7.13-1+b1_amd64.deb ...
Unpacking libopenmpt0t64:amd64 (0.7.13-1+b1) ...
Selecting previously unselected package librabbitmq4:amd64.
Preparing to unpack .../105-librabbitmq4_0.15.0-1+deb13u2_amd64.deb ...
Unpacking librabbitmq4:amd64 (0.15.0-1+deb13u2) ...
Selecting previously unselected package libcjson1:amd64.
Preparing to unpack .../106-libcjson1_1.7.18-3.1+deb13u1_amd64.deb ...
Unpacking libcjson1:amd64 (1.7.18-3.1+deb13u1) ...
Selecting previously unselected package libmbedcrypto16:amd64.
Preparing to unpack .../107-libmbedcrypto16_3.6.6-0.1~deb13u1_amd64.deb ...
Unpacking libmbedcrypto16:amd64 (3.6.6-0.1~deb13u1) ...
Selecting previously unselected package librist4:amd64.
Preparing to unpack .../108-librist4_0.2.11+dfsg-1_amd64.deb ...
Unpacking librist4:amd64 (0.2.11+dfsg-1) ...
Selecting previously unselected package libsrt1.5-gnutls:amd64.
Preparing to unpack .../109-libsrt1.5-gnutls_1.5.4-1+deb13u1_amd64.deb ...
Unpacking libsrt1.5-gnutls:amd64 (1.5.4-1+deb13u1) ...
Selecting previously unselected package libssh-4:amd64.
Preparing to unpack .../110-libssh-4_0.11.5-0+deb13u1_amd64.deb ...
Unpacking libssh-4:amd64 (0.11.5-0+deb13u1) ...
Selecting previously unselected package libnorm1t64:amd64.
Preparing to unpack .../111-libnorm1t64_1.5.9+dfsg-3.1+b2_amd64.deb ...
Unpacking libnorm1t64:amd64 (1.5.9+dfsg-3.1+b2) ...
Selecting previously unselected package libpgm-5.3-0t64:amd64.
Preparing to unpack .../112-libpgm-5.3-0t64_5.3.128~dfsg-2.1+b1_amd64.deb ...
Unpacking libpgm-5.3-0t64:amd64 (5.3.128~dfsg-2.1+b1) ...
Selecting previously unselected package libsodium23:amd64.
Preparing to unpack .../113-libsodium23_1.0.18-1+deb13u1_amd64.deb ...
Unpacking libsodium23:amd64 (1.0.18-1+deb13u1) ...
Selecting previously unselected package libzmq5:amd64.
Preparing to unpack .../114-libzmq5_4.3.5-1+b3_amd64.deb ...
Unpacking libzmq5:amd64 (4.3.5-1+b3) ...
Selecting previously unselected package libavformat61:amd64.
Preparing to unpack .../115-libavformat61_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libavformat61:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libbs2b0:amd64.
Preparing to unpack .../116-libbs2b0_3.1.0+dfsg-8+b1_amd64.deb ...
Unpacking libbs2b0:amd64 (3.1.0+dfsg-8+b1) ...
Selecting previously unselected package libflite1:amd64.
Preparing to unpack .../117-libflite1_2.2-7_amd64.deb ...
Unpacking libflite1:amd64 (2.2-7) ...
Selecting previously unselected package libserd-0-0:amd64.
Preparing to unpack .../118-libserd-0-0_0.32.4-1_amd64.deb ...
Unpacking libserd-0-0:amd64 (0.32.4-1) ...
Selecting previously unselected package libzix-0-0:amd64.
Preparing to unpack .../119-libzix-0-0_0.6.2-1_amd64.deb ...
Unpacking libzix-0-0:amd64 (0.6.2-1) ...
Selecting previously unselected package libsord-0-0:amd64.
Preparing to unpack .../120-libsord-0-0_0.16.18-1_amd64.deb ...
Unpacking libsord-0-0:amd64 (0.16.18-1) ...
Selecting previously unselected package libsratom-0-0:amd64.
Preparing to unpack .../121-libsratom-0-0_0.6.18-1_amd64.deb ...
Unpacking libsratom-0-0:amd64 (0.6.18-1) ...
Selecting previously unselected package liblilv-0-0:amd64.
Preparing to unpack .../122-liblilv-0-0_0.24.26-1_amd64.deb ...
Unpacking liblilv-0-0:amd64 (0.24.26-1) ...
Selecting previously unselected package libmysofa1:amd64.
Preparing to unpack .../123-libmysofa1_1.3.3+dfsg-1_amd64.deb ...
Unpacking libmysofa1:amd64 (1.3.3+dfsg-1) ...
Selecting previously unselected package libvulkan1:amd64.
Preparing to unpack .../124-libvulkan1_1.4.309.0-1_amd64.deb ...
Unpacking libvulkan1:amd64 (1.4.309.0-1) ...
Selecting previously unselected package libplacebo349:amd64.
Preparing to unpack .../125-libplacebo349_7.349.0-3_amd64.deb ...
Unpacking libplacebo349:amd64 (7.349.0-3) ...
Selecting previously unselected package libblas3:amd64.
Preparing to unpack .../126-libblas3_3.12.1-6_amd64.deb ...
Unpacking libblas3:amd64 (3.12.1-6) ...
Selecting previously unselected package libgfortran5:amd64.
Preparing to unpack .../127-libgfortran5_14.2.0-19_amd64.deb ...
Unpacking libgfortran5:amd64 (14.2.0-19) ...
Selecting previously unselected package liblapack3:amd64.
Preparing to unpack .../128-liblapack3_3.12.1-6_amd64.deb ...
Unpacking liblapack3:amd64 (3.12.1-6) ...
Selecting previously unselected package libasyncns0:amd64.
Preparing to unpack .../129-libasyncns0_0.8-6+b5_amd64.deb ...
Unpacking libasyncns0:amd64 (0.8-6+b5) ...
Selecting previously unselected package libflac14:amd64.
Preparing to unpack .../130-libflac14_1.5.0+ds-2_amd64.deb ...
Unpacking libflac14:amd64 (1.5.0+ds-2) ...
Selecting previously unselected package libsndfile1:amd64.
Preparing to unpack .../131-libsndfile1_1.2.2-2+deb13u1_amd64.deb ...
Unpacking libsndfile1:amd64 (1.2.2-2+deb13u1) ...
Selecting previously unselected package libpulse0:amd64.
Preparing to unpack .../132-libpulse0_17.0+dfsg1-2+b1_amd64.deb ...
Unpacking libpulse0:amd64 (17.0+dfsg1-2+b1) ...
Selecting previously unselected package libsphinxbase3t64:amd64.
Preparing to unpack .../133-libsphinxbase3t64_0.8+5prealpha+1-21+b1_amd64.deb ...
Unpacking libsphinxbase3t64:amd64 (0.8+5prealpha+1-21+b1) ...
Selecting previously unselected package libpocketsphinx3:amd64.
Preparing to unpack .../134-libpocketsphinx3_0.8+5prealpha+1-15+b4_amd64.deb ...
Unpacking libpocketsphinx3:amd64 (0.8+5prealpha+1-15+b4) ...
Selecting previously unselected package libpostproc58:amd64.
Preparing to unpack .../135-libpostproc58_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libpostproc58:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libfftw3-double3:amd64.
Preparing to unpack .../136-libfftw3-double3_3.3.10-2+b1_amd64.deb ...
Unpacking libfftw3-double3:amd64 (3.3.10-2+b1) ...
Selecting previously unselected package libsamplerate0:amd64.
Preparing to unpack .../137-libsamplerate0_0.2.2-4+b2_amd64.deb ...
Unpacking libsamplerate0:amd64 (0.2.2-4+b2) ...
Selecting previously unselected package librubberband2:amd64.
Preparing to unpack .../138-librubberband2_3.3.0+dfsg-2+b3_amd64.deb ...
Unpacking librubberband2:amd64 (3.3.0+dfsg-2+b3) ...
Selecting previously unselected package libswscale8:amd64.
Preparing to unpack .../139-libswscale8_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libswscale8:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libvidstab1.1:amd64.
Preparing to unpack .../140-libvidstab1.1_1.1.0-2+b2_amd64.deb ...
Unpacking libvidstab1.1:amd64 (1.1.0-2+b2) ...
Selecting previously unselected package libzimg2:amd64.
Preparing to unpack .../141-libzimg2_3.0.5+ds1-1+b2_amd64.deb ...
Unpacking libzimg2:amd64 (3.0.5+ds1-1+b2) ...
Selecting previously unselected package libavfilter10:amd64.
Preparing to unpack .../142-libavfilter10_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libavfilter10:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libcaca0:amd64.
Preparing to unpack .../143-libcaca0_0.99.beta20-5+deb13u1_amd64.deb ...
Unpacking libcaca0:amd64 (0.99.beta20-5+deb13u1) ...
Selecting previously unselected package libcdio19t64:amd64.
Preparing to unpack .../144-libcdio19t64_2.2.0-4.1~deb13u1_amd64.deb ...
Unpacking libcdio19t64:amd64 (2.2.0-4.1~deb13u1) ...
Selecting previously unselected package libcdio-cdda2t64:amd64.
Preparing to unpack .../145-libcdio-cdda2t64_10.2+2.0.2-1+b1_amd64.deb ...
Unpacking libcdio-cdda2t64:amd64 (10.2+2.0.2-1+b1) ...
Selecting previously unselected package libcdio-paranoia2t64:amd64.
Preparing to unpack .../146-libcdio-paranoia2t64_10.2+2.0.2-1+b1_amd64.deb ...
Unpacking libcdio-paranoia2t64:amd64 (10.2+2.0.2-1+b1) ...
Selecting previously unselected package libdc1394-25:amd64.
Preparing to unpack .../147-libdc1394-25_2.2.6-5_amd64.deb ...
Unpacking libdc1394-25:amd64 (2.2.6-5) ...
Selecting previously unselected package libglvnd0:amd64.
Preparing to unpack .../148-libglvnd0_1.7.0-1+b2_amd64.deb ...
Unpacking libglvnd0:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libxcb-glx0:amd64.
Preparing to unpack .../149-libxcb-glx0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-glx0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxcb-present0:amd64.
Preparing to unpack .../150-libxcb-present0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-present0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxcb-xfixes0:amd64.
Preparing to unpack .../151-libxcb-xfixes0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-xfixes0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxxf86vm1:amd64.
Preparing to unpack .../152-libxxf86vm1_1%3a1.1.4-1+b4_amd64.deb ...
Unpacking libxxf86vm1:amd64 (1:1.1.4-1+b4) ...
Selecting previously unselected package libdrm-amdgpu1:amd64.
Preparing to unpack .../153-libdrm-amdgpu1_2.4.124-2_amd64.deb ...
Unpacking libdrm-amdgpu1:amd64 (2.4.124-2) ...
Selecting previously unselected package libpciaccess0:amd64.
Preparing to unpack .../154-libpciaccess0_0.17-3+b3_amd64.deb ...
Unpacking libpciaccess0:amd64 (0.17-3+b3) ...
Selecting previously unselected package libdrm-intel1:amd64.
Preparing to unpack .../155-libdrm-intel1_2.4.124-2_amd64.deb ...
Unpacking libdrm-intel1:amd64 (2.4.124-2) ...
Selecting previously unselected package libz3-4:amd64.
Preparing to unpack .../156-libz3-4_4.13.3-1_amd64.deb ...
Unpacking libz3-4:amd64 (4.13.3-1) ...
Selecting previously unselected package libllvm19:amd64.
Preparing to unpack .../157-libllvm19_1%3a19.1.7-3+b1_amd64.deb ...
Unpacking libllvm19:amd64 (1:19.1.7-3+b1) ...
Selecting previously unselected package libsensors-config.
Preparing to unpack .../158-libsensors-config_1%3a3.6.2-2_all.deb ...
Unpacking libsensors-config (1:3.6.2-2) ...
Selecting previously unselected package libsensors5:amd64.
Preparing to unpack .../159-libsensors5_1%3a3.6.2-2_amd64.deb ...
Unpacking libsensors5:amd64 (1:3.6.2-2) ...
Selecting previously unselected package libxcb-randr0:amd64.
Preparing to unpack .../160-libxcb-randr0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-randr0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxcb-sync1:amd64.
Preparing to unpack .../161-libxcb-sync1_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-sync1:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxshmfence1:amd64.
Preparing to unpack .../162-libxshmfence1_1.3.3-1_amd64.deb ...
Unpacking libxshmfence1:amd64 (1.3.3-1) ...
Selecting previously unselected package mesa-libgallium:amd64.
Preparing to unpack .../163-mesa-libgallium_25.0.7-2+deb13u1_amd64.deb ...
Unpacking mesa-libgallium:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libwayland-server0:amd64.
Preparing to unpack .../164-libwayland-server0_1.23.1-3_amd64.deb ...
Unpacking libwayland-server0:amd64 (1.23.1-3) ...
Selecting previously unselected package libgbm1:amd64.
Preparing to unpack .../165-libgbm1_25.0.7-2+deb13u1_amd64.deb ...
Unpacking libgbm1:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libgl1-mesa-dri:amd64.
Preparing to unpack .../166-libgl1-mesa-dri_25.0.7-2+deb13u1_amd64.deb ...
Unpacking libgl1-mesa-dri:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libglx-mesa0:amd64.
Preparing to unpack .../167-libglx-mesa0_25.0.7-2+deb13u1_amd64.deb ...
Unpacking libglx-mesa0:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libglx0:amd64.
Preparing to unpack .../168-libglx0_1.7.0-1+b2_amd64.deb ...
Unpacking libglx0:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgl1:amd64.
Preparing to unpack .../169-libgl1_1.7.0-1+b2_amd64.deb ...
Unpacking libgl1:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libiec61883-0:amd64.
Preparing to unpack .../170-libiec61883-0_1.2.0-7_amd64.deb ...
Unpacking libiec61883-0:amd64 (1.2.0-7) ...
Selecting previously unselected package libjack-jackd2-0:amd64.
Preparing to unpack .../171-libjack-jackd2-0_1.9.22~dfsg-4_amd64.deb ...
Unpacking libjack-jackd2-0:amd64 (1.9.22~dfsg-4) ...
Selecting previously unselected package libopenal-data.
Preparing to unpack .../172-libopenal-data_1%3a1.24.2-1_all.deb ...
Unpacking libopenal-data (1:1.24.2-1) ...
Selecting previously unselected package libopenal1:amd64.
Preparing to unpack .../173-libopenal1_1%3a1.24.2-1_amd64.deb ...
Unpacking libopenal1:amd64 (1:1.24.2-1) ...
Selecting previously unselected package libwayland-client0:amd64.
Preparing to unpack .../174-libwayland-client0_1.23.1-3_amd64.deb ...
Unpacking libwayland-client0:amd64 (1.23.1-3) ...
Selecting previously unselected package libdecor-0-0:amd64.
Preparing to unpack .../175-libdecor-0-0_0.2.2-2_amd64.deb ...
Unpacking libdecor-0-0:amd64 (0.2.2-2) ...
Selecting previously unselected package libwayland-cursor0:amd64.
Preparing to unpack .../176-libwayland-cursor0_1.23.1-3_amd64.deb ...
Unpacking libwayland-cursor0:amd64 (1.23.1-3) ...
Selecting previously unselected package libwayland-egl1:amd64.
Preparing to unpack .../177-libwayland-egl1_1.23.1-3_amd64.deb ...
Unpacking libwayland-egl1:amd64 (1.23.1-3) ...
Selecting previously unselected package libxcursor1:amd64.
Preparing to unpack .../178-libxcursor1_1%3a1.2.3-1_amd64.deb ...
Unpacking libxcursor1:amd64 (1:1.2.3-1) ...
Selecting previously unselected package libxi6:amd64.
Preparing to unpack .../179-libxi6_2%3a1.8.2-1_amd64.deb ...
Unpacking libxi6:amd64 (2:1.8.2-1) ...
Selecting previously unselected package libxkbcommon0:amd64.
Preparing to unpack .../180-libxkbcommon0_1.7.0-2_amd64.deb ...
Unpacking libxkbcommon0:amd64 (1.7.0-2) ...
Selecting previously unselected package libxrandr2:amd64.
Preparing to unpack .../181-libxrandr2_2%3a1.5.4-1+b3_amd64.deb ...
Unpacking libxrandr2:amd64 (2:1.5.4-1+b3) ...
Selecting previously unselected package x11-common.
Preparing to unpack .../182-x11-common_1%3a7.7+24+deb13u1_all.deb ...
Unpacking x11-common (1:7.7+24+deb13u1) ...
Selecting previously unselected package libxss1:amd64.
Preparing to unpack .../183-libxss1_1%3a1.2.3-1+b3_amd64.deb ...
Unpacking libxss1:amd64 (1:1.2.3-1+b3) ...
Selecting previously unselected package libsdl2-2.0-0:amd64.
Preparing to unpack .../184-libsdl2-2.0-0_2.32.4+dfsg-1_amd64.deb ...
Unpacking libsdl2-2.0-0:amd64 (2.32.4+dfsg-1) ...
Selecting previously unselected package libxcb-shape0:amd64.
Preparing to unpack .../185-libxcb-shape0_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb-shape0:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libxv1:amd64.
Preparing to unpack .../186-libxv1_2%3a1.0.11-1.1+b3_amd64.deb ...
Unpacking libxv1:amd64 (2:1.0.11-1.1+b3) ...
Selecting previously unselected package libavdevice61:amd64.
Preparing to unpack .../187-libavdevice61_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking libavdevice61:amd64 (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package ffmpeg.
Preparing to unpack .../188-ffmpeg_7%3a7.1.5-0+deb13u1_amd64.deb ...
Unpacking ffmpeg (7:7.1.5-0+deb13u1) ...
Selecting previously unselected package libcc1-0:amd64.
Preparing to unpack .../189-libcc1-0_14.2.0-19_amd64.deb ...
Unpacking libcc1-0:amd64 (14.2.0-19) ...
Selecting previously unselected package libitm1:amd64.
Preparing to unpack .../190-libitm1_14.2.0-19_amd64.deb ...
Unpacking libitm1:amd64 (14.2.0-19) ...
Selecting previously unselected package libasan8:amd64.
Preparing to unpack .../191-libasan8_14.2.0-19_amd64.deb ...
Unpacking libasan8:amd64 (14.2.0-19) ...
Selecting previously unselected package liblsan0:amd64.
Preparing to unpack .../192-liblsan0_14.2.0-19_amd64.deb ...
Unpacking liblsan0:amd64 (14.2.0-19) ...
Selecting previously unselected package libtsan2:amd64.
Preparing to unpack .../193-libtsan2_14.2.0-19_amd64.deb ...
Unpacking libtsan2:amd64 (14.2.0-19) ...
Selecting previously unselected package libubsan1:amd64.
Preparing to unpack .../194-libubsan1_14.2.0-19_amd64.deb ...
Unpacking libubsan1:amd64 (14.2.0-19) ...
Selecting previously unselected package libhwasan0:amd64.
Preparing to unpack .../195-libhwasan0_14.2.0-19_amd64.deb ...
Unpacking libhwasan0:amd64 (14.2.0-19) ...
Selecting previously unselected package libquadmath0:amd64.
Preparing to unpack .../196-libquadmath0_14.2.0-19_amd64.deb ...
Unpacking libquadmath0:amd64 (14.2.0-19) ...
Selecting previously unselected package libgcc-14-dev:amd64.
Preparing to unpack .../197-libgcc-14-dev_14.2.0-19_amd64.deb ...
Unpacking libgcc-14-dev:amd64 (14.2.0-19) ...
Selecting previously unselected package gcc-14-x86-64-linux-gnu.
Preparing to unpack .../198-gcc-14-x86-64-linux-gnu_14.2.0-19_amd64.deb ...
Unpacking gcc-14-x86-64-linux-gnu (14.2.0-19) ...
Selecting previously unselected package gcc-14.
Preparing to unpack .../199-gcc-14_14.2.0-19_amd64.deb ...
Unpacking gcc-14 (14.2.0-19) ...
Selecting previously unselected package gcc-x86-64-linux-gnu.
Preparing to unpack .../200-gcc-x86-64-linux-gnu_4%3a14.2.0-1_amd64.deb ...
Unpacking gcc-x86-64-linux-gnu (4:14.2.0-1) ...
Selecting previously unselected package gcc.
Preparing to unpack .../201-gcc_4%3a14.2.0-1_amd64.deb ...
Unpacking gcc (4:14.2.0-1) ...
Selecting previously unselected package golang-1.24-src.
Preparing to unpack .../202-golang-1.24-src_1.24.4-1_all.deb ...
Unpacking golang-1.24-src (1.24.4-1) ...
Selecting previously unselected package golang-1.24-go.
Preparing to unpack .../203-golang-1.24-go_1.24.4-1_amd64.deb ...
Unpacking golang-1.24-go (1.24.4-1) ...
Selecting previously unselected package golang-src.
Preparing to unpack .../204-golang-src_2%3a1.24~2_all.deb ...
Unpacking golang-src (2:1.24~2) ...
Selecting previously unselected package golang-go:amd64.
Preparing to unpack .../205-golang-go_2%3a1.24~2_amd64.deb ...
Unpacking golang-go:amd64 (2:1.24~2) ...
Selecting previously unselected package libc-dev-bin.
Preparing to unpack .../206-libc-dev-bin_2.41-12+deb13u5_amd64.deb ...
Unpacking libc-dev-bin (2.41-12+deb13u5) ...
Selecting previously unselected package linux-libc-dev.
Preparing to unpack .../207-linux-libc-dev_6.12.118-1_all.deb ...
Unpacking linux-libc-dev (6.12.118-1) ...
Selecting previously unselected package libcrypt-dev:amd64.
Preparing to unpack .../208-libcrypt-dev_1%3a4.4.38-1_amd64.deb ...
Unpacking libcrypt-dev:amd64 (1:4.4.38-1) ...
Selecting previously unselected package rpcsvc-proto.
Preparing to unpack .../209-rpcsvc-proto_1.4.3-1_amd64.deb ...
Unpacking rpcsvc-proto (1.4.3-1) ...
Selecting previously unselected package libc6-dev:amd64.
Preparing to unpack .../210-libc6-dev_2.41-12+deb13u5_amd64.deb ...
Unpacking libc6-dev:amd64 (2.41-12+deb13u5) ...
Selecting previously unselected package libegl-mesa0:amd64.
Preparing to unpack .../211-libegl-mesa0_25.0.7-2+deb13u1_amd64.deb ...
Unpacking libegl-mesa0:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libegl1:amd64.
Preparing to unpack .../212-libegl1_1.7.0-1+b2_amd64.deb ...
Unpacking libegl1:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package xorg-sgml-doctools.
Preparing to unpack .../213-xorg-sgml-doctools_1%3a1.11-1.1_all.deb ...
Unpacking xorg-sgml-doctools (1:1.11-1.1) ...
Selecting previously unselected package x11proto-dev.
Preparing to unpack .../214-x11proto-dev_2024.1-1_all.deb ...
Unpacking x11proto-dev (2024.1-1) ...
Selecting previously unselected package libxau-dev:amd64.
Preparing to unpack .../215-libxau-dev_1%3a1.0.11-1_amd64.deb ...
Unpacking libxau-dev:amd64 (1:1.0.11-1) ...
Selecting previously unselected package libxdmcp-dev:amd64.
Preparing to unpack .../216-libxdmcp-dev_1%3a1.1.5-1_amd64.deb ...
Unpacking libxdmcp-dev:amd64 (1:1.1.5-1) ...
Selecting previously unselected package xtrans-dev.
Preparing to unpack .../217-xtrans-dev_1.4.0-1_all.deb ...
Unpacking xtrans-dev (1.4.0-1) ...
Selecting previously unselected package libxcb1-dev:amd64.
Preparing to unpack .../218-libxcb1-dev_1.17.0-2+b1_amd64.deb ...
Unpacking libxcb1-dev:amd64 (1.17.0-2+b1) ...
Selecting previously unselected package libx11-dev:amd64.
Preparing to unpack .../219-libx11-dev_2%3a1.8.12-1_amd64.deb ...
Unpacking libx11-dev:amd64 (2:1.8.12-1) ...
Selecting previously unselected package libglx-dev:amd64.
Preparing to unpack .../220-libglx-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libglx-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgl-dev:amd64.
Preparing to unpack .../221-libgl-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libgl-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libegl-dev:amd64.
Preparing to unpack .../222-libegl-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libegl-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libfontenc1:amd64.
Preparing to unpack .../223-libfontenc1_1%3a1.1.8-1+b2_amd64.deb ...
Unpacking libfontenc1:amd64 (1:1.1.8-1+b2) ...
Selecting previously unselected package libglvnd-core-dev:amd64.
Preparing to unpack .../224-libglvnd-core-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libglvnd-core-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgles1:amd64.
Preparing to unpack .../225-libgles1_1.7.0-1+b2_amd64.deb ...
Unpacking libgles1:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgles2:amd64.
Preparing to unpack .../226-libgles2_1.7.0-1+b2_amd64.deb ...
Unpacking libgles2:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgles-dev:amd64.
Preparing to unpack .../227-libgles-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libgles-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libopengl0:amd64.
Preparing to unpack .../228-libopengl0_1.7.0-1+b2_amd64.deb ...
Unpacking libopengl0:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libopengl-dev:amd64.
Preparing to unpack .../229-libopengl-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libopengl-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libglvnd-dev:amd64.
Preparing to unpack .../230-libglvnd-dev_1.7.0-1+b2_amd64.deb ...
Unpacking libglvnd-dev:amd64 (1.7.0-1+b2) ...
Selecting previously unselected package libgl1-mesa-dev:amd64.
Preparing to unpack .../231-libgl1-mesa-dev_25.0.7-2+deb13u1_amd64.deb ...
Unpacking libgl1-mesa-dev:amd64 (25.0.7-2+deb13u1) ...
Selecting previously unselected package libice6:amd64.
Preparing to unpack .../232-libice6_2%3a1.1.1-1_amd64.deb ...
Unpacking libice6:amd64 (2:1.1.1-1) ...
Selecting previously unselected package libpkgconf3:amd64.
Preparing to unpack .../233-libpkgconf3_1.8.1-4_amd64.deb ...
Unpacking libpkgconf3:amd64 (1.8.1-4) ...
Selecting previously unselected package libsm6:amd64.
Preparing to unpack .../234-libsm6_2%3a1.2.6-1_amd64.deb ...
Unpacking libsm6:amd64 (2:1.2.6-1) ...
Selecting previously unselected package libunwind8:amd64.
Preparing to unpack .../235-libunwind8_1.8.1-0.1_amd64.deb ...
Unpacking libunwind8:amd64 (1.8.1-0.1) ...
Selecting previously unselected package libv4lconvert0t64:amd64.
Preparing to unpack .../236-libv4lconvert0t64_1.30.1-1_amd64.deb ...
Unpacking libv4lconvert0t64:amd64 (1.30.1-1) ...
Selecting previously unselected package libv4l-0t64:amd64.
Preparing to unpack .../237-libv4l-0t64_1.30.1-1_amd64.deb ...
Unpacking libv4l-0t64:amd64 (1.30.1-1) ...
Selecting previously unselected package libv4l2rds0t64:amd64.
Preparing to unpack .../238-libv4l2rds0t64_1.30.1-1_amd64.deb ...
Unpacking libv4l2rds0t64:amd64 (1.30.1-1) ...
Selecting previously unselected package libxt6t64:amd64.
Preparing to unpack .../239-libxt6t64_1%3a1.2.1-1.2+b2_amd64.deb ...
Unpacking libxt6t64:amd64 (1:1.2.1-1.2+b2) ...
Selecting previously unselected package libxmu6:amd64.
Preparing to unpack .../240-libxmu6_2%3a1.1.3-3+b4_amd64.deb ...
Unpacking libxmu6:amd64 (2:1.1.3-3+b4) ...
Selecting previously unselected package libxpm4:amd64.
Preparing to unpack .../241-libxpm4_1%3a3.5.17-1+deb13u1_amd64.deb ...
Unpacking libxpm4:amd64 (1:3.5.17-1+deb13u1) ...
Selecting previously unselected package libxaw7:amd64.
Preparing to unpack .../242-libxaw7_2%3a1.0.16-1_amd64.deb ...
Unpacking libxaw7:amd64 (2:1.0.16-1) ...
Selecting previously unselected package libxrender-dev:amd64.
Preparing to unpack .../243-libxrender-dev_1%3a0.9.12-1_amd64.deb ...
Unpacking libxrender-dev:amd64 (1:0.9.12-1) ...
Selecting previously unselected package libxfixes-dev:amd64.
Preparing to unpack .../244-libxfixes-dev_1%3a6.0.0-2+b4_amd64.deb ...
Unpacking libxfixes-dev:amd64 (1:6.0.0-2+b4) ...
Selecting previously unselected package libxcursor-dev:amd64.
Preparing to unpack .../245-libxcursor-dev_1%3a1.2.3-1_amd64.deb ...
Unpacking libxcursor-dev:amd64 (1:1.2.3-1) ...
Selecting previously unselected package libxext-dev:amd64.
Preparing to unpack .../246-libxext-dev_2%3a1.3.4-1+b3_amd64.deb ...
Unpacking libxext-dev:amd64 (2:1.3.4-1+b3) ...
Selecting previously unselected package libxfont2:amd64.
Preparing to unpack .../247-libxfont2_1%3a2.0.6-1+deb13u1_amd64.deb ...
Unpacking libxfont2:amd64 (1:2.0.6-1+deb13u1) ...
Selecting previously unselected package libxi-dev:amd64.
Preparing to unpack .../248-libxi-dev_2%3a1.8.2-1_amd64.deb ...
Unpacking libxi-dev:amd64 (2:1.8.2-1) ...
Selecting previously unselected package libxinerama1:amd64.
Preparing to unpack .../249-libxinerama1_2%3a1.1.4-3+b4_amd64.deb ...
Unpacking libxinerama1:amd64 (2:1.1.4-3+b4) ...
Selecting previously unselected package libxinerama-dev:amd64.
Preparing to unpack .../250-libxinerama-dev_2%3a1.1.4-3+b4_amd64.deb ...
Unpacking libxinerama-dev:amd64 (2:1.1.4-3+b4) ...
Selecting previously unselected package libxkbfile1:amd64.
Preparing to unpack .../251-libxkbfile1_1%3a1.1.0-1+b4_amd64.deb ...
Unpacking libxkbfile1:amd64 (1:1.1.0-1+b4) ...
Selecting previously unselected package libxrandr-dev:amd64.
Preparing to unpack .../252-libxrandr-dev_2%3a1.5.4-1+b3_amd64.deb ...
Unpacking libxrandr-dev:amd64 (2:1.5.4-1+b3) ...
Selecting previously unselected package libxxf86vm-dev:amd64.
Preparing to unpack .../253-libxxf86vm-dev_1%3a1.1.4-1+b4_amd64.deb ...
Unpacking libxxf86vm-dev:amd64 (1:1.1.4-1+b4) ...
Selecting previously unselected package pkgconf-bin.
Preparing to unpack .../254-pkgconf-bin_1.8.1-4_amd64.deb ...
Unpacking pkgconf-bin (1.8.1-4) ...
Selecting previously unselected package pkgconf:amd64.
Preparing to unpack .../255-pkgconf_1.8.1-4_amd64.deb ...
Unpacking pkgconf:amd64 (1.8.1-4) ...
Selecting previously unselected package pkg-config:amd64.
Preparing to unpack .../256-pkg-config_1.8.1-4_amd64.deb ...
Unpacking pkg-config:amd64 (1.8.1-4) ...
Selecting previously unselected package v4l-utils.
Preparing to unpack .../257-v4l-utils_1.30.1-1_amd64.deb ...
Unpacking v4l-utils (1.30.1-1) ...
Selecting previously unselected package x11-xkb-utils.
Preparing to unpack .../258-x11-xkb-utils_7.7+9_amd64.deb ...
Unpacking x11-xkb-utils (7.7+9) ...
Selecting previously unselected package xserver-common.
Preparing to unpack .../259-xserver-common_2%3a21.1.16-1.3+deb13u4_all.deb ...
Unpacking xserver-common (2:21.1.16-1.3+deb13u4) ...
Selecting previously unselected package xvfb.
Preparing to unpack .../260-xvfb_2%3a21.1.16-1.3+deb13u4_amd64.deb ...
Unpacking xvfb (2:21.1.16-1.3+deb13u4) ...
Setting up libgme0:amd64 (0.6.3-7+b2) ...
Setting up libchromaprint1:amd64 (1.5.1-7) ...
Setting up golang-1.24-src (1.24.4-1) ...
Setting up libhwy1t64:amd64 (1.2.0-2+b2) ...
Setting up libgraphite2-3:amd64 (1.3.14-2+deb13u1) ...
Setting up libxcb-dri3-0:amd64 (1.17.0-2+b1) ...
Setting up liblcms2-2:amd64 (2.16-2+deb13u2) ...
Setting up libpixman-1-0:amd64 (0.44.0-3) ...
Setting up libdvdread8t64:amd64 (6.1.3-2) ...
Setting up libudfread0:amd64 (1.1.2-1+b2) ...
Setting up libnorm1t64:amd64 (1.5.9+dfsg-3.1+b2) ...
Setting up libsharpyuv0:amd64 (1.5.0-0.1) ...
Setting up libwayland-server0:amd64 (1.23.1-3) ...
Setting up libaom3:amd64 (3.12.1-1+deb13u1) ...
Setting up libx11-xcb1:amd64 (2:1.8.12-1) ...
Setting up libpciaccess0:amd64 (0.17-3+b3) ...
Setting up librabbitmq4:amd64 (0.15.0-1+deb13u2) ...
Setting up libraw1394-11:amd64 (2.1.2-2+b2) ...
Setting up libc-l10n (2.41-12+deb13u5) ...
Setting up libsodium23:amd64 (1.0.18-1+deb13u1) ...
Setting up libxcb-xfixes0:amd64 (1.17.0-2+b1) ...
Setting up libogg0:amd64 (1.3.5-3+b2) ...
Setting up liblerc4:amd64 (4.0.0+ds-5) ...
Setting up libspeex1:amd64 (1.2.1-3) ...
Setting up libshine3:amd64 (3.1.1-2+b2) ...
Setting up libcaca0:amd64 (0.99.beta20-5+deb13u1) ...
Setting up libvpl2 (1:2.14.0-1+b1) ...
Setting up libxpm4:amd64 (1:3.5.17-1+deb13u1) ...
Setting up libglvnd-core-dev:amd64 (1.7.0-1+b2) ...
Setting up libxi6:amd64 (2:1.8.2-1) ...
Setting up libx264-164:amd64 (2:0.164.3108+git31e19f9-2+b1) ...
Setting up libtwolame0:amd64 (0.4.0-2+b2) ...
Setting up libxrender1:amd64 (1:0.9.12-1) ...
Setting up libdatrie1:amd64 (0.2.13-3+b1) ...
Setting up libgsm1:amd64 (1.0.22-1+b2) ...
Setting up libxcb-render0:amd64 (1.17.0-2+b1) ...
Setting up libzix-0-0:amd64 (0.6.2-1) ...
Setting up libglvnd0:amd64 (1.7.0-1+b2) ...
Setting up libcodec2-1.2:amd64 (1.2.0-3) ...
Setting up libxcb-glx0:amd64 (1.17.0-2+b1) ...
Setting up libgdk-pixbuf2.0-common (2.42.12+dfsg-4+deb13u1) ...
Setting up libmysofa1:amd64 (1.3.3+dfsg-1) ...
Setting up libxcb-shape0:amd64 (1.17.0-2+b1) ...
Setting up binutils-common:amd64 (2.44-3) ...
Setting up x11-common (1:7.7+24+deb13u1) ...
Setting up libsensors-config (1:3.6.2-2) ...
Setting up libcdio19t64:amd64 (2.2.0-4.1~deb13u1) ...
Setting up libdeflate0:amd64 (1.23-2) ...
Setting up linux-libc-dev (6.12.118-1) ...
Setting up libctf-nobfd0:amd64 (2.44-3) ...
Setting up libxcb-shm0:amd64 (1.17.0-2+b1) ...
Setting up libmpg123-0t64:amd64 (1.32.10-1+deb13u1) ...
Setting up libgomp1:amd64 (14.2.0-19) ...
Setting up libcjson1:amd64 (1.7.18-3.1+deb13u1) ...
Setting up libxvidcore4:amd64 (2:1.3.7-1+b2) ...
Setting up locales (2.41-12+deb13u5) ...
Generating locales (this might take a while)...
  en_US.UTF-8... done
Generation complete.
Setting up libunwind8:amd64 (1.8.1-0.1) ...
Setting up libjbig0:amd64 (2.1-6.1+b2) ...
Setting up libsframe1:amd64 (2.44-3) ...
Setting up libopengl0:amd64 (1.7.0-1+b2) ...
Setting up libxxf86vm1:amd64 (1:1.1.4-1+b4) ...
Setting up libsnappy1v5:amd64 (1.2.2-1) ...
Setting up libcdio-cdda2t64:amd64 (10.2+2.0.2-1+b1) ...
Setting up libxcb-present0:amd64 (1.17.0-2+b1) ...
Setting up libpgm-5.3-0t64:amd64 (5.3.128~dfsg-2.1+b1) ...
Setting up libtheoraenc1:amd64 (1.2.0~alpha1+dfsg-6) ...
Setting up xtrans-dev (1.4.0-1) ...
Setting up libfontenc1:amd64 (1:1.1.8-1+b2) ...
Setting up libz3-4:amd64 (4.13.3-1) ...
Setting up libblas3:amd64 (3.12.1-6) ...
update-alternatives: using /usr/lib/x86_64-linux-gnu/blas/libblas.so.3 to provide /usr/lib/x86_64-linux-gnu/libblas.so.3 (libblas.so.3-x86_64-linux-gnu) in auto mode
Setting up libpkgconf3:amd64 (1.8.1-4) ...
Setting up rpcsvc-proto (1.4.3-1) ...
Setting up libgles2:amd64 (1.7.0-1+b2) ...
Setting up libjpeg62-turbo:amd64 (1:2.1.5-4) ...
Setting up libva2:amd64 (2.22.0-3) ...
Setting up libsvtav1enc2:amd64 (2.3.0+dfsg-1) ...
Setting up libmpfr6:amd64 (4.2.2-1) ...
Setting up libxfixes3:amd64 (1:6.0.0-2+b4) ...
Setting up libxcb-sync1:amd64 (1.17.0-2+b1) ...
Setting up libgles1:amd64 (1.7.0-1+b2) ...
Setting up libfribidi0:amd64 (1.0.16-1) ...
Setting up libopus0:amd64 (1.5.2-2) ...
Setting up libquadmath0:amd64 (14.2.0-19) ...
Setting up libxinerama1:amd64 (2:1.1.4-3+b4) ...
Setting up libcdio-paranoia2t64:amd64 (10.2+2.0.2-1+b1) ...
Setting up libdc1394-25:amd64 (2.2.6-5) ...
Setting up libxv1:amd64 (2:1.0.11-1.1+b3) ...
Setting up fonts-dejavu-mono (2.37-8) ...
Setting up libmpc3:amd64 (1.3.1-1+b3) ...
Setting up libvorbis0a:amd64 (1.3.7-3) ...
Setting up libxrandr2:amd64 (2:1.5.4-1+b3) ...
Setting up fonts-dejavu-core (2.37-8) ...
Setting up libflac14:amd64 (1.5.0+ds-2) ...
Setting up golang-1.24-go (1.24.4-1) ...
Setting up pkgconf-bin (1.8.1-4) ...
Setting up libsensors5:amd64 (1:3.6.2-2) ...
Setting up libfftw3-double3:amd64 (3.3.10-2+b1) ...
Setting up libssh-4:amd64 (0.11.5-0+deb13u1) ...
Setting up libgfortran5:amd64 (14.2.0-19) ...
Setting up libvulkan1:amd64 (1.4.309.0-1) ...
Setting up libwebp7:amd64 (1.5.0-0.1) ...
Setting up libubsan1:amd64 (14.2.0-19) ...
Setting up libnuma1:amd64 (2.0.19-1) ...
Setting up libvidstab1.1:amd64 (1.1.0-2+b2) ...
Setting up libvpx9:amd64 (1.15.0-2.1+deb13u1) ...
Setting up libsrt1.5-gnutls:amd64 (1.5.4-1+deb13u1) ...
Setting up libflite1:amd64 (2.2-7) ...
Setting up libdav1d7:amd64 (1.5.1-1) ...
Setting up ocl-icd-libopencl1:amd64 (2.3.3-1) ...
Setting up libasyncns0:amd64 (0.8-6+b5) ...
Setting up libxshmfence1:amd64 (1.3.3-1) ...
Setting up libhwasan0:amd64 (14.2.0-19) ...
Setting up libvdpau1:amd64 (1.5-3+b1) ...
Setting up libcrypt-dev:amd64 (1:4.4.38-1) ...
Setting up libtiff6:amd64 (4.7.0-3+deb13u3) ...
Setting up libbs2b0:amd64 (3.1.0+dfsg-8+b1) ...
Setting up libxcb-randr0:amd64 (1.17.0-2+b1) ...
Setting up librav1e0.7:amd64 (0.7.1-9+b2) ...
Setting up libasan8:amd64 (14.2.0-19) ...
Setting up libv4l2rds0t64:amd64 (1.30.1-1) ...
Setting up libzimg2:amd64 (3.0.5+ds1-1+b2) ...
Setting up libopenjp2-7:amd64 (2.5.3-2.1~deb13u2) ...
Setting up libharfbuzz0b:amd64 (10.2.0-1+deb13u1) ...
Setting up libopenal-data (1:1.24.2-1) ...
Setting up libthai-data (0.1.29-2) ...
Setting up xorg-sgml-doctools (1:1.11-1.1) ...
Setting up libgdk-pixbuf-2.0-0:amd64 (2.42.12+dfsg-4+deb13u1) ...
Setting up libunibreak6:amd64 (6.1-3) ...
Setting up libwayland-egl1:amd64 (1.23.1-3) ...
Setting up libxss1:amd64 (1:1.2.3-1+b3) ...
Setting up libmbedcrypto16:amd64 (3.6.6-0.1~deb13u1) ...
Setting up libxkbfile1:amd64 (1:1.1.0-1+b4) ...
Setting up libtsan2:amd64 (14.2.0-19) ...
Setting up libopengl-dev:amd64 (1.7.0-1+b2) ...
Setting up libbinutils:amd64 (2.44-3) ...
Setting up libisl23:amd64 (0.27-1) ...
Setting up libc-dev-bin (2.41-12+deb13u5) ...
Setting up libx265-215:amd64 (4.1-2) ...
Setting up libsamplerate0:amd64 (0.2.2-4+b2) ...
Setting up golang-src (2:1.24~2) ...
Setting up libwebpmux3:amd64 (1.5.0-0.1) ...
Setting up libdrm-common (2.4.124-2) ...
Setting up libjxl0.11:amd64 (0.11.2-0.1~deb13u3) ...
Setting up libxfont2:amd64 (1:2.0.6-1+deb13u1) ...
Setting up libcc1-0:amd64 (14.2.0-19) ...
Setting up libzvbi-common (0.2.44-1) ...
Setting up liblsan0:amd64 (14.2.0-19) ...
Setting up libmp3lame0:amd64 (3.100-6+b3) ...
Setting up libitm1:amd64 (14.2.0-19) ...
Setting up libvorbisenc2:amd64 (1.3.7-3) ...
Setting up libdvdnav4:amd64 (6.1.1-3+b1) ...
Setting up libiec61883-0:amd64 (1.2.0-7) ...
Setting up libserd-0-0:amd64 (0.32.4-1) ...
Setting up libxkbcommon0:amd64 (1.7.0-2) ...
Setting up libwayland-client0:amd64 (1.23.1-3) ...
Setting up libctf0:amd64 (2.44-3) ...
Setting up libavc1394-0:amd64 (0.5.4-5+b2) ...
Setting up libllvm19:amd64 (1:19.1.7-3+b1) ...
Setting up libice6:amd64 (2:1.1.1-1) ...
Setting up liblapack3:amd64 (3.12.1-6) ...
update-alternatives: using /usr/lib/x86_64-linux-gnu/lapack/liblapack.so.3 to provide /usr/lib/x86_64-linux-gnu/liblapack.so.3 (liblapack.so.3-x86_64-linux-gnu) in auto mode
Setting up libzmq5:amd64 (4.3.5-1+b3) ...
Setting up libv4lconvert0t64:amd64 (1.30.1-1) ...
Setting up libzvbi0t64:amd64 (0.2.44-1) ...
Setting up golang-go:amd64 (2:1.24~2) ...
Setting up libsoxr0:amd64 (0.1.3-4+b2) ...
Setting up fontconfig-config (2.15.0-2.3) ...
Setting up libxcursor1:amd64 (1:1.2.3-1) ...
Setting up libopenal1:amd64 (1:1.24.2-1) ...
Setting up pkgconf:amd64 (1.8.1-4) ...
Setting up librist4:amd64 (0.2.11+dfsg-1) ...
Setting up libthai0:amd64 (0.1.29-2+b1) ...
Setting up libvorbisfile3:amd64 (1.3.7-3) ...
Setting up libgprofng0:amd64 (2.44-3) ...
Setting up libplacebo349:amd64 (7.349.0-3) ...
Setting up pkg-config:amd64 (1.8.1-4) ...
Setting up cpp-14-x86-64-linux-gnu (14.2.0-19) ...
Setting up cpp-14 (14.2.0-19) ...
Setting up librubberband2:amd64 (3.3.0+dfsg-2+b3) ...
Setting up libv4l-0t64:amd64 (1.30.1-1) ...
Setting up libjack-jackd2-0:amd64 (1.9.22~dfsg-4) ...
Setting up libdrm2:amd64 (2.4.124-2) ...
Setting up libva-drm2:amd64 (2.22.0-3) ...
Setting up libsord-0-0:amd64 (0.16.18-1) ...
Setting up libwayland-cursor0:amd64 (1.23.1-3) ...
Setting up libsratom-0-0:amd64 (0.6.18-1) ...
Setting up libdecor-0-0:amd64 (0.2.2-2) ...
Setting up libc6-dev:amd64 (2.41-12+deb13u5) ...
Setting up libsndfile1:amd64 (1.2.2-2+deb13u1) ...
Setting up libgcc-14-dev:amd64 (14.2.0-19) ...
Setting up libva-x11-2:amd64 (2.22.0-3) ...
Setting up libsm6:amd64 (2:1.2.6-1) ...
Setting up liblilv-0-0:amd64 (0.24.26-1) ...
Setting up libopenmpt0t64:amd64 (0.7.13-1+b1) ...
Setting up binutils-x86-64-linux-gnu (2.44-3) ...
Setting up libdrm-amdgpu1:amd64 (2.4.124-2) ...
Setting up cpp-x86-64-linux-gnu (4:14.2.0-1) ...
Setting up libpulse0:amd64 (17.0+dfsg1-2+b1) ...
Setting up libdrm-intel1:amd64 (2.4.124-2) ...
Setting up binutils (2.44-3) ...
Setting up v4l-utils (1.30.1-1) ...
Setting up libavutil59:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libpostproc58:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libsphinxbase3t64:amd64 (0.8+5prealpha+1-21+b1) ...
Setting up libswresample5:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libswscale8:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libxt6t64:amd64 (1:1.2.1-1.2+b2) ...
Setting up cpp (4:14.2.0-1) ...
Setting up gcc-14-x86-64-linux-gnu (14.2.0-19) ...
Setting up mesa-libgallium:amd64 (25.0.7-2+deb13u1) ...
Setting up libxmu6:amd64 (2:1.1.3-3+b4) ...
Setting up gcc-x86-64-linux-gnu (4:14.2.0-1) ...
Setting up libgbm1:amd64 (25.0.7-2+deb13u1) ...
Setting up libgl1-mesa-dri:amd64 (25.0.7-2+deb13u1) ...
Setting up libxaw7:amd64 (2:1.0.16-1) ...
Setting up gcc-14 (14.2.0-19) ...
Setting up libpocketsphinx3:amd64 (0.8+5prealpha+1-15+b4) ...
Setting up libegl-mesa0:amd64 (25.0.7-2+deb13u1) ...
Setting up libegl1:amd64 (1.7.0-1+b2) ...
Setting up libsdl2-2.0-0:amd64 (2.32.4+dfsg-1) ...
Setting up libglx-mesa0:amd64 (25.0.7-2+deb13u1) ...
Setting up libglx0:amd64 (1.7.0-1+b2) ...
Setting up x11-xkb-utils (7.7+9) ...
Setting up gcc (4:14.2.0-1) ...
Setting up libgl1:amd64 (1.7.0-1+b2) ...
Setting up xserver-common (2:21.1.16-1.3+deb13u4) ...
Setting up xvfb (2:21.1.16-1.3+deb13u4) ...
Processing triggers for systemd (257.13-1~deb13u1) ...
Processing triggers for man-db (2.13.1-1) ...
Processing triggers for sgml-base (1.31+nmu1) ...
Setting up libfontconfig1:amd64 (2.15.0-2.3) ...
Setting up libbluray2:amd64 (1:1.3.4-1+b2) ...
Setting up x11proto-dev (2024.1-1) ...
Setting up fontconfig (2.15.0-2.3) ...
Regenerating fonts cache... done.
Setting up libxau-dev:amd64 (1:1.0.11-1) ...
Processing triggers for libc-bin (2.41-12+deb13u5) ...
Setting up libpango-1.0-0:amd64 (1.56.3-1) ...
Setting up libcairo2:amd64 (1.18.4-1+b1) ...
Setting up libxdmcp-dev:amd64 (1:1.1.5-1) ...
Setting up libass9:amd64 (1:0.17.3-1+deb13u1) ...
Setting up libtheoradec1:amd64 (1.2.0~alpha1+dfsg-6) ...
Setting up libcairo-gobject2:amd64 (1.18.4-1+b1) ...
Setting up libpangoft2-1.0-0:amd64 (1.56.3-1) ...
Setting up libpangocairo-1.0-0:amd64 (1.56.3-1) ...
Setting up libxcb1-dev:amd64 (1.17.0-2+b1) ...
Setting up libx11-dev:amd64 (2:1.8.12-1) ...
Setting up librsvg2-2:amd64 (2.60.0+dfsg-1+deb13u1) ...
Setting up libxfixes-dev:amd64 (1:6.0.0-2+b4) ...
Setting up libavcodec61:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libxext-dev:amd64 (2:1.3.4-1+b3) ...
Setting up libglx-dev:amd64 (1.7.0-1+b2) ...
Setting up libxi-dev:amd64 (2:1.8.2-1) ...
Setting up libxrender-dev:amd64 (1:0.9.12-1) ...
Setting up libgl-dev:amd64 (1.7.0-1+b2) ...
Setting up libegl-dev:amd64 (1.7.0-1+b2) ...
Setting up libxcursor-dev:amd64 (1:1.2.3-1) ...
Setting up libxxf86vm-dev:amd64 (1:1.1.4-1+b4) ...
Setting up libavformat61:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libxrandr-dev:amd64 (2:1.5.4-1+b3) ...
Setting up libavfilter10:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libxinerama-dev:amd64 (2:1.1.4-3+b4) ...
Setting up libgles-dev:amd64 (1.7.0-1+b2) ...
Setting up libavdevice61:amd64 (7:7.1.5-0+deb13u1) ...
Setting up libglvnd-dev:amd64 (1.7.0-1+b2) ...
Setting up libgl1-mesa-dev:amd64 (25.0.7-2+deb13u1) ...
Setting up ffmpeg (7:7.1.5-0+deb13u1) ...
Processing triggers for libc-bin (2.41-12+deb13u5) ...

```

Retry install exit code:0

## Verified versions and prerequisites

```sh
go version
```

```text
go version go1.24.4 linux/amd64
```
Exit:0

```sh
go env GOOS GOARCH CGO_ENABLED GOTOOLCHAIN
```

```text
linux
amd64
1
auto
```
Exit:0

```sh
gcc --version
```

```text
gcc (Debian 14.2.0-19) 14.2.0
Copyright (C) 2024 Free Software Foundation, Inc.
This is free software; see the source for copying conditions.  There is NO
warranty; not even for MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.

```
Exit:0

```sh
pkg-config --modversion gl x11 xcursor xrandr xinerama xi xxf86vm
```

```text
1.2
1.8.12
1.2.3
1.5.4
1.1.4
1.8.2
1.1.4
```
Exit:0

```sh
ffmpeg -version
```

```text
ffmpeg version 7.1.5-0+deb13u1 Copyright (c) 2000-2026 the FFmpeg developers
built with gcc 14 (Debian 14.2.0-19)
configuration: --prefix=/usr --extra-version=0+deb13u1 --toolchain=hardened --libdir=/usr/lib/x86_64-linux-gnu --incdir=/usr/include/x86_64-linux-gnu --arch=amd64 --enable-gpl --disable-stripping --disable-libmfx --disable-omx --enable-gnutls --enable-libaom --enable-libass --enable-libbs2b --enable-libcdio --enable-libcodec2 --enable-libdav1d --enable-libflite --enable-libfontconfig --enable-libfreetype --enable-libfribidi --enable-libglslang --enable-libgme --enable-libgsm --enable-libharfbuzz --enable-libmp3lame --enable-libmysofa --enable-libopenjpeg --enable-libopenmpt --enable-libopus --enable-librubberband --enable-libshine --enable-libsnappy --enable-libsoxr --enable-libspeex --enable-libtheora --enable-libtwolame --enable-libvidstab --enable-libvorbis --enable-libvpx --enable-libwebp --enable-libx265 --enable-libxml2 --enable-libxvid --enable-libzimg --enable-openal --enable-opencl --enable-opengl --disable-sndio --enable-libvpl --enable-libdc1394 --enable-libdrm --enable-libiec61883 --enable-chromaprint --enable-frei0r --enable-ladspa --enable-libbluray --enable-libcaca --enable-libdvdnav --enable-libdvdread --enable-libjack --enable-libpulse --enable-librabbitmq --enable-librist --enable-libsrt --enable-libssh --enable-libsvtav1 --enable-libx264 --enable-libzmq --enable-libzvbi --enable-lv2 --enable-sdl2 --enable-libplacebo --enable-librav1e --enable-pocketsphinx --enable-librsvg --enable-libjxl --enable-shared
libavutil      59. 39.100 / 59. 39.100
libavcodec     61. 19.101 / 61. 19.101
libavformat    61.  7.103 / 61.  7.103
libavdevice    61.  3.100 / 61.  3.100
libavfilter    10.  5.100 / 10.  5.100
libswscale      8.  3.100 /  8.  3.100
libswresample   5.  3.100 /  5.  3.100
libpostproc    58.  3.100 / 58.  3.100
```
Exit:0

```sh
v4l2-ctl --version
```

```text
v4l2-ctl 1.30.1
```
Exit:0

```sh
dpkg-query -W '-f=${Package}	${Version}
' golang-go golang-1.24-go gcc gcc-14 libc6 libc6-dev pkg-config libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev ffmpeg v4l-utils xvfb xauth libgl1-mesa-dri
```

```text
ffmpeg	7:7.1.5-0+deb13u1
gcc	4:14.2.0-1
gcc-14	14.2.0-19
golang-1.24-go	1.24.4-1
golang-go	2:1.24~2
libc6	2.41-12+deb13u5
libc6-dev	2.41-12+deb13u5
libgl1-mesa-dev	25.0.7-2+deb13u1
libgl1-mesa-dri	25.0.7-2+deb13u1
libx11-dev	2:1.8.12-1
libxcursor-dev	1:1.2.3-1
libxi-dev	2:1.8.2-1
libxinerama-dev	2:1.1.4-3+b4
libxrandr-dev	2:1.5.4-1+b3
libxxf86vm-dev	1:1.1.4-1+b4
pkg-config	1.8.1-4
v4l-utils	1.30.1-1
xauth	1:1.1.2-1.1
xvfb	2:21.1.16-1.3+deb13u4
```
Exit:0

### C/X11/OpenGL smoke

Temporary files automatically removed. No telescope application executed. Source:

```c
#include <stdio.h>
#include <X11/Xlib.h>
#include <X11/Xcursor/Xcursor.h>
#include <X11/extensions/Xrandr.h>
#include <X11/extensions/Xinerama.h>
#include <X11/extensions/XInput.h>
#include <X11/extensions/xf86vmode.h>
#include <GL/gl.h>
#include <GL/glx.h>
int main(void) { Display *d=XOpenDisplay(NULL); if(!d)return 2; int attr[]={GLX_RGBA,None}; XVisualInfo *v=glXChooseVisual(d,DefaultScreen(d),attr); if(!v)return 3; GLXContext c=glXCreateContext(d,v,NULL,True); if(!c)return 4; Colormap cm=XCreateColormap(d,RootWindow(d,v->screen),v->visual,AllocNone); XSetWindowAttributes a={0}; a.colormap=cm; Window w=XCreateWindow(d,RootWindow(d,v->screen),0,0,64,64,0,v->depth,InputOutput,v->visual,CWColormap,&a); if(!glXMakeCurrent(d,w,c))return 5; printf("GL renderer: %s\nGL version: %s\n",glGetString(GL_RENDERER),glGetString(GL_VERSION)); glXMakeCurrent(d,None,NULL); glXDestroyContext(d,c);XDestroyWindow(d,w);XFreeColormap(d,cm);XFree(v);XCloseDisplay(d);return 0; }
```
```sh
gcc /tmp/telescope-env-smoke-i4p2vn09/gl-smoke.c -o /tmp/telescope-env-smoke-i4p2vn09/gl-smoke -lGL -lX11 -lXcursor -lXrandr -lXinerama -lXi -lXxf86vm
```

```text
```
Exit:0

```sh
xvfb-run -a -s '-screen 0 640x480x24 -nolisten tcp' /tmp/telescope-env-smoke-i4p2vn09/gl-smoke
```

```text
GL renderer: llvmpipe (LLVM 19.1.7, 256 bits)
GL version: 4.5 (Compatibility Profile) Mesa 25.0.7-2+deb13u1
```
Exit:0

### Go standard-library smoke

`GOTOOLCHAIN=local GOPROXY=off GO111MODULE=off go run <temporary hello.go>`

```text
Go standard library smoke OK
```
Exit:0

### FFmpeg synthetic smoke

```sh
ffmpeg -hide_banner -v error -f lavfi -i testsrc=size=64x48:rate=5 -frames:v 5 -f null -
```

```text
```
Exit:0

## Result and limits

Environment ready. Go1.24.4 linux/amd64, GCC14.2.0, CGO_ENABLED=1; FFmpeg7.1.5, v4l2-ctl1.30.1. C headers/link test and Xvfb GL context passed with llvmpipe/LLVM19.1.7 and OpenGL4.5 Mesa25.0.7. Go standard-library smoke passed with network module downloads disabled. FFmpeg synthetic five-frame null-output smoke passed. The telescope application itself was not tested by this task.

Final minimal install:259 new packages, four libc/locales upgrades, zero removals. Apt estimated924MB extra disk use. First attempt fetched most of240MB, then failed on stale URLs; retry required16.2MB additional downloads from248MB total selected archives, using the existing package cache. Documentation umbrella packages were excluded from the final plan. Apt update returned0; its stdout was not retained due to buffered log writing, while both install attempts and refreshed simulation are retained above. No Wayland development extras were needed.

Only local build packages were installed. No network configuration changes, remote installations, module loading, V4L2 loopback provisioning, serial opens, camera opens or application dependency/manifest changes were performed. The Go dependency owner remains cassini. Target runtime findings are recorded separately in jumper-runtime.md. A built CGO executable still needs GLIBC requirement inspection against target2.39; local build success alone does not establish target compatibility.

## Executable ABI follow-up

See [binary-compatibility.md](binary-compatibility.md): exact built SHA256a50eaabb0d2d4e3a2ffe109d0ad0582228d88619b9ef841fd2cd92ecbb4dee24 passed static ABI preflight against jumperglibc2.39, including all112 imported GLIBC symbol/version pairs and checkedGL/X11 SONAMEs. No remote application launch or deployment occurred; runtime behavior remains untested there.

Focused --info rebuild: currentbinarySHA256`8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`,32449488bytes. LocalABIcomparisonmatched the previous112symbol/versionimports andDT_NEEDEDexactly;targetABIpreflight remains applicable without anotherremoteaudit.See[binary-compatibility.md](binary-compatibility.md).
