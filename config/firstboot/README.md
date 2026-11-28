# First-run preferences

`defaults.json` describes locale, keyboard, appearance, privacy, session lock, touch mode, taskbar behavior, backup reminder and cloud-sync defaults. `fox-firstboot` writes a private per-account `profile.json` and completion marker.

The requested username is stored as a preference only. Actual Linux account creation must be performed by the installer/account service, not by the unprivileged preference writer. Cloud sync is off by default and `syncSystem` is forced false.
