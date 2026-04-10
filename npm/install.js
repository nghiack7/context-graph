#!/usr/bin/env node

const { execSync } = require("child_process");
const fs = require("fs");
const path = require("path");
const https = require("https");

const VERSION = require("./package.json").version;
const REPO = "nghiack7/context-graph";

const PLATFORM_MAP = {
  darwin: "darwin",
  linux: "linux",
  win32: "windows",
};

const ARCH_MAP = {
  x64: "amd64",
  arm64: "arm64",
};

const platform = PLATFORM_MAP[process.platform];
const arch = ARCH_MAP[process.arch];

if (!platform || !arch) {
  console.error(
    `Unsupported platform: ${process.platform}/${process.arch}`
  );
  process.exit(1);
}

const ext = platform === "windows" ? ".exe" : "";
const binaryName = `context-graph-${platform}-${arch}${ext}`;
const url = `https://github.com/${REPO}/releases/download/v${VERSION}/${binaryName}`;

const binDir = path.join(__dirname, "bin");
const binPath = path.join(binDir, `context-graph${ext}`);

fs.mkdirSync(binDir, { recursive: true });

console.log(`Downloading context-graph v${VERSION} for ${platform}/${arch}...`);

// Try GitHub release first, fall back to building from source
function downloadOrBuild() {
  try {
    execSync(`curl -fsSL "${url}" -o "${binPath}"`, { stdio: "inherit" });
    fs.chmodSync(binPath, 0o755);
    console.log("Installed context-graph successfully.");
  } catch {
    console.log("Binary not found, building from source...");
    try {
      execSync("go version", { stdio: "pipe" });
      execSync(
        `go install github.com/${REPO}/cmd/context-graph@v${VERSION}`,
        { stdio: "inherit" }
      );
      const gopath = execSync("go env GOPATH", { encoding: "utf-8" }).trim();
      const goBin = path.join(gopath, "bin", `context-graph${ext}`);
      if (fs.existsSync(goBin)) {
        fs.copyFileSync(goBin, binPath);
        fs.chmodSync(binPath, 0o755);
      }
      console.log("Built context-graph from source.");
    } catch {
      console.error(
        "Failed to install. Please install Go and run: go install github.com/personal/context-graph/cmd/context-graph@latest"
      );
      process.exit(1);
    }
  }
}

downloadOrBuild();
