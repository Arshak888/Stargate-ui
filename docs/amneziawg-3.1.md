# AmneziaWG 3.1 upgrade

This branch upgrades Stargate-ui's existing AmneziaWG integration; it does not add a second VPN protocol or replace the stable main branch.

## What changes

- Pins the official amneziawg-linux-kernel-module source at commit 63ed35de3d3f135b17e8eae0b84949e7700303be (protocol version 3.1.20261113-02).
- Upgrades github.com/Jipok/wgctrl-go to v1.3.0, which understands the 1.x, 2.0, 3.0 and 3.1 netlink formats.
- Keeps the DKMS package version at 1.0.0, while patching the embedded Kbuild file so the loaded kernel module reports the actual protocol version from upstream version.h. This lets the panel distinguish an old module from the new 3.1 module.
- Adds per-inbound generation selection: 1.0, 2.0 or 3.1. Existing inbounds without a generation field are migrated as 1.0 and retain their existing magic headers and client profiles.
- Generates and persists the 3.1 header-protection key, padding/timing ranges, random-trailer and cookie-control settings. These are applied to the kernel and included in exported client profiles.
- Refuses 3.x configuration/export while the old kernel module is installed. 1.x and 2.0 profiles remain available on the current generation-2 module.

## Build

Clone with submodules, or run the normal build script (it initializes the AmneziaWG source submodule even when --quick skips the larger third-party submodules):

```bash
git checkout feature/amneziawg-3.1
./build.sh --arch amd64
```

The build pins the AmneziaWG source. The --latest option only advances the Xray/telemt third-party submodules; it does not move the AmneziaWG source pin.

## Existing server migration

The panel deliberately does not replace a loaded older kernel module during normal startup because doing so would disconnect active tunnels. After installing the new Stargate-ui binary, schedule a maintenance window and run:

```bash
sudo bash scripts/upgrade-amneziawg-3.1.sh
```

The script backs up the old source/DKMS state, stops the panel, removes AWG interfaces, unloads and removes the old DKMS module, then starts the panel so it can build and load the embedded 3.1 source. For a custom systemd unit name, set STARGATE_UI_UNIT before running the script.

Keep each inbound on its saved generation initially. After confirming that existing clients reconnect, switch one test inbound to 3.1, save it, export a new profile, and test with a 3.1-capable AmneziaWG client. Only then migrate other inbounds; profiles for an inbound must be re-exported when its generation changes.

## Validation still required

The branch has not yet been built against the target VPS kernel. Before merging or deploying broadly, run the Go tests/build, build the DKMS module on each supported distro/kernel family, verify modinfo -F version amneziawg reports 3.1.20261113-02, and test 1.0, 2.0 and 3.1 client handshakes separately.
