#!/bin/sh
# Custom ACPI handler for AirChatOS: keep Wi-Fi Access Point alive even when lid closes on battery.
case "$1:$2:$3:$4" in
button/power:PWRF:* | button/power:PBTN:*)
    logger -t acpid "Power button pressed, shutting down cleanly"
    /sbin/poweroff
    ;;
button/lid:*:close:*)
    logger -t acpid "Lid closed - ignoring suspend to keep AirChatOS Wi-Fi AP active"
    ;;
ac_adapter:*:*:*0)
    logger -t acpid "AC unplugged - keeping AirChatOS Wi-Fi AP active"
    ;;
esac
exit 0
