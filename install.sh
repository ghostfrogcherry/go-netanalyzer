#!/bin/bash
# Install Go NetAnalyzer

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "Building netanalyzer..."
go build -o netanalyzer ./cmd/netanalyzer

echo "Installing binary to /usr/local/bin..."
sudo cp "$SCRIPT_DIR/netanalyzer" /usr/local/bin/

echo "Installing launch script..."
sudo cp "$SCRIPT_DIR/launch.sh" /usr/local/bin/launch-netanalyzer
sudo chmod +x /usr/local/bin/launch-netanalyzer

echo "Installing icon..."
sudo mkdir -p /usr/local/share/icons/
if [ -f "$SCRIPT_DIR/netanalyzer.png" ]; then
    sudo cp "$SCRIPT_DIR/netanalyzer.png" /usr/local/share/icons/
else
    echo "PNG icon not found, using SVG..."
    sudo cp "$SCRIPT_DIR/icon.svg" /usr/local/share/icons/netanalyzer.svg"
fi

echo "Installing desktop entry..."
sudo cp "$SCRIPT_DIR/netanalyzer.desktop" /usr/local/share/applications/

echo "Installation complete!"
echo "You can now run 'netanalyzer' from terminal or find it in your app launcher."
