# go-media-converter

## Description
A media conversion tool written in Go, focused on simplicity and direct control over multimedia processing.

The project leverages FFmpeg (via Go bindings) to perform format conversion and media transformations, making it suitable for learning low-level media pipelines as well as building custom conversion workflows.

Key features:
- Video and audio format conversion
- Direct interaction with FFmpeg libraries
- Lightweight and minimal design
- Extensible processing pipeline

## Install

### Requirements
- Go (1.20+ recommended)
- FFmpeg libraries

### Platforms
- Linux
- Windows

### Install
git clone https://github.com/GoldenFealla/go-media-converter  
cd go-media-converter  
go mod tidy  

## Instruction

### Run
go run main.go

### Usage
- Provide input media file
- Specify desired output format via output file extension
- The program handles decoding, conversion, and encoding

### Notes
- Built for learning and experimentation with media processing
- Performance depends on FFmpeg configuration and system capabilities
- Can be extended to support advanced features (filters, streaming, batch processing)
