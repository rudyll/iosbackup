# iOS Backup for Home Assistant OS

This app is prepared for HA Yellow. Its backup root is `/backups/iosbackup`, which must be a **network storage share named `iosbackup`** in Home Assistant Settings → System → Storage, with usage **Share**. Check that the share is mounted and has enough free space before starting the app. Do not select the Home Assistant local share for phone backups.

The app stores pairing records and application settings in its private data folder. Home Assistant mounts USB devices and udev, and runs the app on the host network for iPhone discovery. It does not request full hardware access. USB pairing and complete backup on HA Yellow still need a real device test.

The web interface is `http://<HA host>:9000`. At first start, read the randomly generated administrator password from the app's **Logs** tab. Save it securely. The backup encryption password is separate and is entered in the web interface.

This app is an independent installation. It does not read or migrate the existing Synology instance. Keep the Synology backup and pairing directories intact until successful device backup and recovery checks establish a replacement.
