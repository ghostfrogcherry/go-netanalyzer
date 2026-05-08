#!/bin/bash
# Launch script for Go NetAnalyzer

# Check if running as root
if [ "$EUID" -eq 0 ]; then
    /usr/local/bin/netanalyzer -i eth0
else
    # Try kitty first (user's preferred terminal)
    if command -v kitty &> /dev/null; then
        kitty --hold sudo /usr/local/bin/netanalyzer -i eth0 &
    elif command -v alacritty &> /dev/null; then
        alacritty -e sudo /usr/local/bin/netanalyzer -i eth0 &
    elif command -v gnome-terminal &> /dev/null; then
        gnome-terminal -- sudo /usr/local/bin/netanalyzer -i eth0 &
    else
        # Fallback: use pkexec if available
        if command -v pkexec &> /dev/null; then
            pkexec /usr/local/bin/netanalyzer -i eth0
        else
            # Last resort: x-terminal-emulator
            x-terminal-emulator -e "sudo /usr/local/bin/netanalyzer -i eth0" 2>/dev/null ||
            xterm -e "sudo /usr/local/bin/netanalyzer -i eth0"
        fi
    fi
fi
