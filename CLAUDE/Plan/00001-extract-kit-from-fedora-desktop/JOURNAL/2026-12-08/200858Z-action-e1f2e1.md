## 20:08 · action · — — Phase 5 runbook pins v0.4.0

The Phase 5 runbook pinned v0.1.0, and the kit has moved on: v0.2.0 broke the gitx, systemd, stdinread and reexec surfaces, kitinfo is gone, and the frame arrived in v0.3.0 and v0.4.0. A consumer that pinned v0.1.0 would have to port to an API this repository no longer holds. The runbook now pins v0.4.0 and lists, section 1a, the changes a caller makes by hand (checked against git diff v0.1.0 v0.4.0); Tasks 5.1 and 5.3 name the same pin, and the status line says what is open.
