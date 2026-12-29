# mameshiba

A tiny CLI that prints a random fun fact in a speech bubble, said by a [Mameshiba](https://en.wikipedia.org/wiki/Mameshiba_(franchise))-style bean dog.

```
 ╭─────────────────────────────────────────╮
 │ ねえ、知ってる？                        │
 │ It's against the law to burp, or sneeze │
 │ in a church in Nebraska, USA.           │
 ╰─────────────────────────────────────────╯
   ╲
  (◕ ᴥ ◕ ᗜ   )
```
## Options

```console
$ mameshiba                       # bubble and bean in the terminal
$ mameshiba -plain                # only print the fact
$ mameshiba | ./other             # only the fact is piped
$ mameshiba -tui                  # tui mode
$ mameshiba -tui -interval=30s    # set the period
```

An example of using mameshiba with ``cowsay``:

```console
$ mameshiba | cowsay -f udder

 _________________________________________
/ In the Philippine jungle, the yo-yo was \
\ first used as a weapon.                 /
 -----------------------------------------
  \
   \    (__)
        o o\
       ('') \---------
          \           \
           |          |\
           ||---(  )_|| *
           ||    UU  ||
           ==        ==

```

## Build and run

Facts are fetched live, so you need an internet connection.

### Using Go

```console
$ git clone https://github.com/gktgtrkmn/mameshiba
$ cd mameshiba
$ go run .
```

To build a binary:

```console
$ go build -o mameshiba .
$ ./mameshiba
```

### With Nix

Run without installing:

```console
$ nix run github:gktgtrkmn/mameshiba
```

Install into your profile:

```console
$ nix profile install github:gktgtrkmn/mameshiba#mameshiba
```

Upgrade the profile to master:

```console
$ nix profile upgrade mameshiba
```

For development, `nix develop` gives you a shell with Go, gopls, and gotools.

## Plan

- Facts currently come from the [Useless Facts API](https://uselessfacts.jsph.pl/).
- Later: a local table of trivia in the style of the original Mameshiba commercials, so the tool works offline.
