#!/usr/bin/env node

const { spawn } = require('child_process');
const path = require('path');
const os = require('os');

// Map Node's os.platform() and os.arch() to your binary filenames
const platform = os.platform(); // 'linux', 'darwin'
const arch = os.arch();         // 'x64', 'arm64'

const binaryMap = {
  'darwin-arm64': 'taito-darwin-arm64',
  'darwin-x64': 'taito-darwin-amd64',
  'linux-x64': 'taito-linux-amd64',
  'linux-arm64': 'taito-linux-arm64',
};

const binaryName = binaryMap[`${platform}-${arch}`];

if (!binaryName) {
  console.error(`Unsupported platform/architecture: ${platform}-${arch}`);
  process.exit(1);
}

const binaryPath = path.join(__dirname, '..', 'binaries', binaryName);

// Run the Go binary
const child = spawn(binaryPath, process.argv.slice(2), {
  stdio: 'inherit' // This passes through colors, prompts, and logs
});

child.on('exit', (code) => {
  process.exit(code);
});