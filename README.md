# Sona - Audio Transcription Tool (CLI)

Turn audio files and YouTube videos into text with just a few commands. Sona uses local transcription engines (whisper.cpp and NVIDIA Parakeet via sherpa-onnx) — fully offline, no API keys required.

## Quick Install

### Homebrew Installation (Recommended for macOS/Linux)

**Install via Homebrew:**
```bash
# Add the Sona tap
brew tap harsh-2002/homebrew-sona

# Install Sona
brew install sona
```

**Update Sona later:**
```bash
brew upgrade sona
```

### One-liner Installation (Alternative)

**Linux/macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/Harsh-2002/Sona/main/install.sh | sudo sh
```

**With wget:**
```bash
wget -qO- https://raw.githubusercontent.com/Harsh-2002/Sona/main/install.sh | sudo sh
```

### Manual Installation

1. **Download the installer:**
   ```bash
   curl -O https://raw.githubusercontent.com/Harsh-2002/Sona/main/install.sh
   chmod +x install.sh
   ```

2. **Run the installer (requires sudo):**
   ```bash
   sudo ./install.sh
   ```

### Uninstalling Sona

**Remove Sona completely:**
```bash
sudo ./install.sh --uninstall
```

The uninstaller will:
- Remove the Sona binary
- Ask if you want to remove auto-installed dependencies (yt-dlp, FFmpeg, whisper-cli, sherpa-onnx-offline)
- Clean up configuration files and models

**Note**: The installer requires root privileges to install Sona system-wide in `/usr/local/bin/`, making it accessible from anywhere on your system.

## Direct Downloads

If you prefer to download manually, here are the direct links for each platform:

### Linux
- **AMD64**: [sona-linux-amd64](https://s3.ctl.qzz.io/artifact/sona/sona-linux-amd64)
- **ARM64**: [sona-linux-arm64](https://s3.ctl.qzz.io/artifact/sona/sona-linux-arm64)

### macOS
- **Intel**: [sona-darwin-amd64](https://s3.ctl.qzz.io/artifact/sona/sona-darwin-amd64)
- **Apple Silicon**: [sona-darwin-arm64](https://s3.ctl.qzz.io/artifact/sona/sona-darwin-arm64)

### Windows
- **AMD64**: [sona-windows-amd64.exe](https://s3.ctl.qzz.io/artifact/sona/sona-windows-amd64.exe)
- **ARM64**: [sona-windows-arm64.exe](https://s3.ctl.qzz.io/artifact/sona/sona-windows-arm64.exe)

## What Sona Does

- **Audio Files** - Convert any audio file (MP3, WAV, M4A, etc.) to text
- **YouTube Videos** - Download and transcribe YouTube videos automatically
- **Fully Offline** - Transcription runs locally via whisper.cpp or sherpa-onnx, no internet needed
- **No API Keys** - Everything works out of the box after setup
- **Multiple Engines** - Whisper and NVIDIA Parakeet models for speed/accuracy tradeoffs
- **Flexible Output** - Save transcripts wherever you want with smart naming
- **Interactive** - Step-by-step guidance when you need it

## What You Need

- **Storage Space** - For whisper models (~75MB to ~3GB depending on model) and transcripts
- **C Compiler** (Linux/macOS) - Required to build whisper.cpp (`gcc`, `clang`, or `cc`)
- **Internet Connection** - Only needed for YouTube downloads and initial setup

The installer automatically handles dependencies like `yt-dlp`, `FFmpeg`, `whisper-cli`, and `sherpa-onnx-offline` for you. After installation, run `sona install` to set up everything for your platform.

## How Sona Works

Sona is built with Go and uses these main parts:

- **CLI Interface** - Easy commands for transcription
- **YouTube Downloader** - Gets audio from YouTube videos
- **Audio Converter** - Converts audio to 16kHz mono WAV for transcription engines
- **whisper.cpp Engine** - Local speech-to-text transcription (Whisper models)
- **sherpa-onnx Engine** - NVIDIA Parakeet models for high-accuracy transcription
- **Model Manager** - Download and manage transcription models
- **Configuration Manager** - Keeps your settings organized

## Built With

- **Go 1.24+** - Fast, reliable programming language
- **Cobra** - Professional command-line interface
- **Viper** - Smart configuration management
- **whisper.cpp** - High-performance local speech recognition
- **sherpa-onnx** - NVIDIA Parakeet model inference

## Building from Source

If you want to build Sona yourself:

```bash
git clone https://github.com/Harsh-2002/Sona.git
cd Sona
go build -o sona cmd/sona/main.go
```

## How to Use Sona

### Setup

After installing sona, run the setup command to install all dependencies and the default model:

```bash
sona install
```

This will install yt-dlp, FFmpeg, whisper-cli, sherpa-onnx-offline, and download the default `small` model.

### Basic Commands

**Transcribe a local audio file:**
```bash
sona transcribe audio.mp3
```

**Transcribe a YouTube video:**
```bash
sona transcribe https://youtube.com/watch?v=VIDEO_ID
```

**Use a specific model:**
```bash
sona transcribe audio.mp3 --model large
```

**Start interactive mode:**
```bash
sona interactive
```

**Check system status:**
```bash
sona status
```

### Model Management

**Download a model:**
```bash
sona model download small
```

**List available/downloaded models:**
```bash
sona model list
```

**Remove a model:**
```bash
sona model remove large
```

### Command Options

- `--output` - Save transcript to specific file
- `--model` - Choose model (tiny, base, small, medium, large, turbo, parakeet-0.6b-v2, parakeet-0.6b-v3)

## Transcription Models

Sona supports two transcription engines with multiple models:

### Whisper Models (whisper.cpp)

Supports **99 languages**. Powered by OpenAI's Whisper via whisper.cpp.

| Model  | Params | Size   | Speed    | WER     | Best For |
|--------|--------|--------|----------|---------|----------|
| tiny   | 39M    | ~75MB  | Fastest  | ~7.6%   | Quick drafts, weak hardware |
| base   | 74M    | ~142MB | Fast     | ~5.0%   | Light transcription |
| small  | 244M   | ~466MB | Balanced | ~3.4%   | General use (default) |
| medium | 769M   | ~1.5GB | Slower   | ~2.9%   | Professional quality |
| large  | 1.5B   | ~3GB   | Slowest  | ~2.4%   | Maximum accuracy |
| turbo  | 809M   | ~1.6GB | Fast     | ~2.5%   | Best speed/accuracy ratio |

### Parakeet Models (NVIDIA, via sherpa-onnx)

Powered by NVIDIA's NeMo framework. Faster inference than Whisper on CPU, with competitive accuracy. Uses Token-and-Duration Transducer (TDT) architecture.

| Model            | Params | Size   | WER (HF avg) | Languages            |
|------------------|--------|--------|--------------|----------------------|
| parakeet-0.6b-v2 | 600M   | ~630MB | ~6.0%        | English (with punctuation) |
| parakeet-0.6b-v3 | 600M   | ~630MB | ~6.3%        | 25 European languages |

**WER** = Word Error Rate on HuggingFace Open ASR Leaderboard (lower is better). Note: Whisper and Parakeet WER numbers are measured on different benchmark mixes, so direct comparison requires care. Parakeet v2 beats Whisper large-v3 on English-specific benchmarks (e.g., LibriSpeech clean: 1.92% vs 2.01%).

The default model is `small` (Whisper), which offers a good balance of speed and accuracy.

## Where Transcripts Go

By default, transcripts are saved to:
- **`~/sona/`** - Default output directory
- **Custom path** - Use `--output` flag
- **Smart naming** - Based on original filename with date

## Settings

Sona stores your settings in `~/.sona/config.toml`:

- **Default Model** - Preferred transcription model
- **Output Directory** - Where to save transcripts

Models are stored in `~/.sona/models/`.

## When Things Go Wrong

### Common Problems

**"whisper-cli not found"**
- Run `sona install` to build and install whisper-cli
- Requires a C compiler (gcc/clang) on Linux/macOS

**"model not downloaded"**
- Run `sona model download <name>` to download the model
- Run `sona model list` to see available models

**"yt-dlp not found"**
- Run `sona install` to install dependencies

**"FFmpeg not found"**
- Run `sona install` to install dependencies

**"xz utility not found" or "failed to extract FFmpeg archive"**
- Install xz-utils: `sudo apt-get install xz-utils` (Ubuntu/Debian) or `sudo yum install xz` (CentOS/RHEL)

**"Permission denied"**
- Run installer with `sudo ./install.sh`
- Check file permissions

### Debugging

**Check the log file:**
```bash
cat ~/.sona/sona.log
```

The log file contains detailed information about:
- Dependency installation
- YouTube downloads
- Audio processing
- Transcription steps
- Error details

**Location:** `~/.sona/sona.log`

**macOS Note:** On macOS, Sona automatically installs both `ffmpeg` and `ffprobe` from evermeet.cx, which are required for YouTube audio extraction.

**Path Consistency:** On all Unix-like systems (Linux, macOS, BSD), dependencies are installed to `~/bin/` for consistent behavior across platforms.

**System Requirements:** Some Linux distributions may require the `xz-utils` package for FFmpeg installation. If you encounter extraction errors, install it with:
- **Ubuntu/Debian**: `sudo apt-get install xz-utils`
- **CentOS/RHEL**: `sudo yum install xz`
- **Alpine**: `apk add xz`

### Updating Sona

**If installed via Homebrew:**
```bash
brew upgrade sona
```

**If installed via installer:**
```bash
sudo ./install.sh
```

The installer automatically detects if you have an older version and updates it.

### Getting Help

- **Check logs** - Look for error messages
- **Run status** - `sona status` to check dependencies
- **Check internet** - Ensure connectivity for YouTube downloads
- **Update Sona** - Get the latest version

## Automated Builds

Sona automatically builds and uploads new binaries on every push to `main` or `master` branches. The GitHub Actions workflow:

- **Builds for all platforms** - Linux, macOS, Windows (AMD64/ARM64)
- **Uploads to MinIO** - Public bucket at `https://s3.ctl.qzz.io/artifact/sona/`
- **No manual releases** - Everything happens automatically
- **Always up-to-date** - Latest code = latest binaries

## What's Coming Next

- **Batch Processing** - Handle multiple files at once
- **Export Formats** - JSON, SRT, VTT support
- **Real-time Transcription** - Live audio processing
- **Speaker Diarization** - Identify different speakers
- **Translation** - Translate audio to English

## Want to Help?

Contributions are welcome! Here's how:

1. **Fork the repository**
2. **Create a feature branch**
3. **Make your changes**
4. **Test thoroughly**
5. **Submit a pull request**

## Thanks To

- **whisper.cpp** - For high-performance local speech recognition
- **sherpa-onnx** - For NVIDIA Parakeet model inference
- **NVIDIA NeMo** - For the Parakeet TDT models
- **Go Community** - For excellent tools and libraries
- **Open Source** - For making this possible

## Need Help?

- **GitHub Issues** - Report bugs and request features
- **Documentation** - Check this README first
- **Community** - Join discussions and get help

---

**Made for easy, offline audio transcription**
