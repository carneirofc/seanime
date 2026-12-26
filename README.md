<p align="center">
<a href="https://seanime.app/">
<img src="docs/images/seanime-logo.png" alt="preview" width="70px"/>
</a>
</p>

<h1 align="center"><b>Seanime</b></h1>

<p align="center">
<img src="https://s3.seanime.app/sea/img-20260508-090529-ioc20pjr--sq2.webp" alt="preview" width="100%"/>
</p>

<p align="center">
  <a href="https://seanime.app/docs">Documentation</a> |
  <a href="https://github.com/carneirofc/seanime/releases">Latest release (this fork)</a> |
  <a href="https://github.com/5rahim/seanime/releases">Upstream releases</a> |
  <a href="https://seanime.app/docs/policies">Copyright</a>
</p>

<div align="center">
  <a href="https://github.com/carneirofc/seanime/releases">
    <img src="https://img.shields.io/github/v/release/carneirofc/seanime?style=flat-square&color=blue" alt="" />
  </a>
  <a href="https://github.com/carneirofc/seanime/releases">
    <img src="https://img.shields.io/github/downloads/carneirofc/seanime/total?style=flat-square&color=blue" alt="" />
  </a>
	<a href="https://discord.gg/Aruz7wdAaf">
	  <img src="https://img.shields.io/discord/1224767201551192224?style=flat-square&logo=Discord&color=blue&label=Discord" alt="discord">
	</a>
  <a href="https://github.com/sponsors/5rahim">
    <img src="https://img.shields.io/static/v1?label=Sponsor&style=flat-square&message=%E2%9D%A4&logo=GitHub&color=%23fe8e86" alt="" />
  </a>
</div>


<h5 align="center">
Leave a star if you like the project! ⭐️
</h5>

> [!NOTE]
> **This is a personal fork of [Seanime](https://github.com/5rahim/seanime) by [5rahim](https://github.com/5rahim).**
> I maintain it according to my own needs, so it may diverge from the author's work. That's why I keep this build/version in parallel.
> For the original, upstream project please visit [5rahim/seanime](https://github.com/5rahim/seanime). Please support the original author via [GitHub Sponsors](https://github.com/sponsors/5rahim).

## About

Seanime is a **media server** with a **web interface** for managing your local library, streaming anime and reading manga.

> [!IMPORTANT]
>Seanime does not provide, host, or distribute any media content. Users are responsible for obtaining media through legal means and complying with their local laws. Extensions listed on the app are unaffiliated with Seanime and may be removed if they violated copyright laws. </strong>


## Features

- **Cross-platform**: Server binaries for Windows, Linux, and macOS (with optional system tray), companion and mobile server apps for iOS and Android
- **Seanime Tenji**: Companion app for iOS and Android to browse your library, manage your AniList, stream content, and enjoy offline access. Connect to your existing Seanime server or host your own directly on your mobile device with the Mobile Server app
- **AniList Integration**: Browse and manage your lists, discover anime and manga
- **Custom Sources**: Support for adding non-AniList anime and manga series 
- **Library Management**: Fast and smart scanning of local files without strict naming conventions or folder structures
- **Torrent Integration**: Built-in torrent search engine via extensions and downloading support with qBittorrent, Transmission, Torbox, Real-Debrid, AllDebrid and Premiumize
- **Torrent Streaming**: Stream torrents directly to the media player without waiting for downloads (supports Bittorrent, Torbox, Real-Debrid, AllDebrid and Premiumize)
- **Online Streaming**: Watch anime from online sources directly within the app via extensions
- **Auto Downloader**: Automatically track and download new episodes with customizable filters and advanced features (prioritization, scoring, delay, etc.)
- **Extension Marketplace**: In-app repository to install and manage extensions for online streaming, manga sources, and torrent providers
- **Manga Reader**: Read chapters from your local library or via extensions with a unified interface
- **Transcoding & Direct Play**: Stream your library to any device web browser with on-the-fly transcoding or direct play
- **External Player Support**: Seamless integration with MPV, VLC, and MPC-HC
- **Mobile Player Integration**: Open files and streams in mobile players (Outplayer, VLC, etc.) via intents or deep links
- **Playlists**: Create and manage playlists for a seamless binge watching experience
- **Customizable UI**: Personalize the interface with color themes, background images, and layout options
- **Discord Rich Presence**: Display your watching activity automatically
- **Offline Mode**: Access your anime and manga library without an internet connection
- **Schedule**: Track upcoming releases and missed episodes

## Get started

**[How to install Seanime](docs/INSTALL.md)**: Windows, Linux (Arch package, AppImage, binary),
macOS, Docker and Podman, with how to verify, upgrade and uninstall each.

Then open <http://127.0.0.1:43211>. For using Seanime, read the
[upstream documentation](https://seanime.app/docs).

<br>

## Goal

This is a one-person project and may not meet every use case. If it doesn’t fully fit your needs, other tools might be a better match.

### Not planned

- Built-in support for other trackers such as MyAnimeList, Trakt, SIMKL, etc.
- Built-in support for other media players
- Built-in localization (translations)


Consider sponsoring or sharing the project if you want to see more features implemented.

## Sponsors

The maintenance of this project is made possible by the sponsors.

<p align="center">
<!-- real-sponsors --><a href="https://github.com/TorBox-App"><img src="https:&#x2F;&#x2F;github.com&#x2F;TorBox-App.png" width="60px" alt="User avatar: TorBox-App" /></a><!-- real-sponsors -->
<!-- real-sponsors --><a href="https://github.com/Ikyion"><img src="https:&#x2F;&#x2F;github.com&#x2F;Ikyion.png" width="60px" alt="User avatar: Ikyion" /></a><!-- real-sponsors -->
<!-- real-sponsors --><a href="https://github.com/osayed0001"><img src="https:&#x2F;&#x2F;github.com&#x2F;osayed0001.png" width="60px" alt="User avatar: osayed0001" /></a><!-- real-sponsors -->
</p>

## Tech stack

* Server: [Go](https://go.dev/)
* Frontend: [React](https://reactjs.org/), [Rsbuild/Rspack](https://rsbuild.rs/), [Tanstack Router](https://tanstack.com/router)

## Development and Build

You need [Go](https://go.dev/doc/install) 1.27+ and [Node.js](https://nodejs.org/en/download) 24 with [pnpm](https://pnpm.io/installation) 12. From the repository root:

```bash
pnpm install      # install dependencies
pnpm run dev      # develop: Go server + web UI with reloading, open http://127.0.0.1:43210
pnpm run build    # release build: dist/seanime, web UI embedded
```

| To... | Read |
| --- | --- |
| Build, develop, test, see every command | [DEVELOPMENT_AND_BUILD.md](DEVELOPMENT_AND_BUILD.md) |
| Run it as a server (Docker/Podman, reverse proxy, OIDC) | [deploy/README.md](deploy/README.md) |
| Install a release, on any platform | [docs/INSTALL.md](docs/INSTALL.md) |
| Package it, or install your own build | [packaging/README.md](packaging/README.md) |
| Know how releases are versioned, updated and verified | [docs/DISTRIBUTION.md](docs/DISTRIBUTION.md) |
| Cut a release | [docs/RELEASING.md](docs/RELEASING.md) |
| Contribute | [CONTRIBUTING.md](CONTRIBUTING.md) |

<br>

<br>

> [!NOTE]
> For copyright-related requests, please contact the maintainer using the contact information provided on [the website](https://seanime.app/docs/policies).
