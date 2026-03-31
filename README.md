# hibiki

A TUI music player built in Go, designed to play your local music library.

## What it is

hibiki is a terminal-based music player that uses [bubbletea](https://github.com/charmbracelet/bubbletea) and the charm ecosystem for its interface. Right now it focuses on local music playback — you point it at your music folder and it plays.

## Where it's going

The plan is to eventually add support for remote music servers and protocols like Subsonic, Ampache, Navidrome, and others. The local player is the foundation everything else builds on.

## Building

```bash
go build
```

## Usage

```bash
./hibiki
```
