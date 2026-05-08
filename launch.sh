#!/bin/bash
# Launch script for Go NetAnalyzer
# This script is called by the desktop entry

# Check if running as root
if [ "$EUID" -eq 0 ]; then
    /usr/local/bin/netanalyzer -i eth0
else
    # Use pkexec for graphical password prompt (works with GNOME/KDE)
    if command -v pkexec &> /dev/null; then
        pkexec /usr/local/bin/netanalyzer -i eth0
    elif command -v gksu &> /dev/null; then
        gksu /usr/local/bin/netanalyzer -i eth0
    elif command -v kdesu &> /dev/null; then
        kdesu -c "/usr/local/bin/netanalyzer -i eth0"
    else
        # Fallback: use sudo in terminal
        x-terminal-emulator -e "sudo /usr/local/bin/netanalyzer -i eth0" 2>/dev/null ||
        gnome-terminal -e "sudo /usr/local/bin/netanalyzer -i eth0" 2>/dev/null ||
        konsole -e "sudo /usr/local/bin/netanalyzer -i eth0" 2>/dev/null ||
        xterm -e "sudo /usr/local/bin/netanalyzer -i eth0"
    fi
fi
