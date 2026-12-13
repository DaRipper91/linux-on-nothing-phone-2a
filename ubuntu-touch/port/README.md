# Ubuntu Touch device folder for the Nothing Phone (2a)

**Experimental.** The system image built from this boots with Droidian's boot images; the boot images it builds boot-loop. Newer fixes in `overlay/` have not been through `build.sh` yet. See [`../README.md`](../README.md).

`build.sh` assembles the images from the kernel packages and the Mali and Wi-Fi modules; the comment at its top shows how to run it. `overlay/` holds this phone's settings and `deviceinfo` its description.

## Credits

The layout and the `ofono` settings come from the UBports [Volla Tablet port](https://gitlab.com/ubports/porting/reference-device-ports/halium13/volla-tablet/volla-mimir) (Apache 2.0). The build uses UBports' [halium-generic-adaptation-build-tools](https://gitlab.com/ubports/porting/community-ports/halium-generic-adaptation-build-tools) and Halium's [initramfs-tools-halium](https://github.com/halium/initramfs-tools-halium).
