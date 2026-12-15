#!/usr/bin/env python3
"""Catch the MediaTek preloader on /dev/ttyACM* and ask it to enter fastboot.

For a phone that no longer reaches fastboot by its buttons. Run this, then connect the
phone over USB. It writes nothing to the phone. Needs pyserial (python3-pyserial) and
permission to open the serial port. Kept from bring-up; not re-tested since.
"""
import glob, subprocess, sys, time
import serial

end = time.time() + 180
while time.time() < end:
    if subprocess.run(["fastboot", "devices"], capture_output=True, text=True).stdout.strip():
        print("fastboot is up", time.strftime("%T"))
        sys.exit(0)
    for port in glob.glob("/dev/ttyACM*"):
        try:
            with serial.Serial(port, 115200, timeout=0.1, write_timeout=0.5) as s:
                reply, stop = b"", time.time() + 3
                while time.time() < stop and b"TOOBTSAF" not in reply:
                    s.write(b"FASTBOOT")
                    reply += s.read(64)
            print(time.strftime("%T"), port, "reply", reply[-32:])
        except Exception as exc:
            print(time.strftime("%T"), port, type(exc).__name__, exc)
        time.sleep(4)
    time.sleep(0.05)
sys.exit("no fastboot after 180 s")
