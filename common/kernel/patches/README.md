# Changes on top of Nothing's kernel source

Source: https://github.com/NothingOSS/android_kernel_5.15_nothing_mt6886 (branch `mt6886/Pacman/t`, base `c09392da48d41a814258665c617249fa765ab222`).
These patches and the packaging in `../debian` record the kernel-source changes used by the kit. Apply with `git am`. A complete rebuild from the current directory layout has not been verified; the tested `vendor_boot` had four display modules appended manually. See [device notes](../../../droidian/docs/DEVICE_NOTES.md).
