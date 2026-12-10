<h1 align="center">Moon Miner</h1>

<p align="center">A hard roguelite about mining asteroids and outrunning pirates, played entirely over SSH.</p>

<p align="center">
  <a href="https://github.com/MyNameIs-Nigel/ssh-moonminer/actions/workflows/ci.yml"><img src="https://github.com/MyNameIs-Nigel/ssh-moonminer/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI on main"></a>
  <a href="https://github.com/MyNameIs-Nigel/ssh-moonminer/actions/workflows/release.yml"><img src="https://github.com/MyNameIs-Nigel/ssh-moonminer/actions/workflows/release.yml/badge.svg?event=release" alt="Release workflow"></a>
  <a href="https://github.com/MyNameIs-Nigel/ssh-moonminer/releases/latest"><img src="https://img.shields.io/github/v/release/MyNameIs-Nigel/ssh-moonminer?label=latest%20release" alt="Latest release"></a>
</p>

```sh
ssh ssharcade.dev
```

<p align="center">
  <img src="docs/media/mining.png" width="740" alt="Moon Miner cockpit mid-run: hull, fuel and hold gauges, a pirate ETA, and an asteroid with a lit pressure point">
</p>

<p align="center">
  Pick <b>MOON MINER</b> in the <a href="https://github.com/MyNameIs-Nigel/ssh-arcadelobby">SSH Arcade</a> lobby.
  Your SSH key is your save. No key? You can still play as a guest, but nothing is kept.
</p>

## How to play

Fly out, crack a rock, and get home before the pirates find you.

1. **Star Chart.** Pick a ring and launch. Back at port, sell cargo, refuel and repair.
2. **Asteroid Belt.** Scan the contacts, then lock one and fly to it.
3. **Mining.** When a pressure point lights up, hit it with `E` or `Space`. The pirate ETA keeps
   dropping, so press `Q` to bail.
4. **Pirates.** If they reach you, pay tribute, refuse, or fight if your ship is armed.

A full hold makes you slow to escape. Lose the ship and you lose its cargo, but your credits stay.
Press `?` on any screen for its controls. Work out the rest yourself.

## Run it locally

You need Go (version in [`go.mod`](go.mod)) and an SSH client.

```sh
go run ./cmd/dev-moonminer
ssh -p 2222 -o StrictHostKeyChecking=accept-new localhost
```

The dev server saves to `var/dev/` and enables a dev-tools overlay (`Ctrl+D`). For the production
setup, run `MOONMINER_LISTEN_PORT=2222 go run ./cmd/ssh-moonminer` instead; it saves to `var/`.
To run the game behind the lobby with the rest of the fleet, see
[ssh-arcadelobby](https://github.com/MyNameIs-Nigel/ssh-arcadelobby).

[Docs](docs/README.md) · [Releasing](docs/releasing.md) · [Restore drills](scripts/restore-drill/) · [MIT license](LICENSE) · [Third-party notices](NOTICE)
