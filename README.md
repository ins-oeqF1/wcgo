# wcgo

Count the unique words in text files and print the most frequent ones as a
ranked table. Built for scanning generated `ssh -G` output, `sshd_config`
files, and logs where the same directive names keep repeating.

## Quick start

```sh
go build -o wcgo .
./wcgo --top 5 sshd_config
```

Sample output:

```
 1  host                    6
 2  port                    4
 3  hostname                3
 4  user                    2
 5  identityfile            1

words   46      unique  19
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | Words to print; `0` prints every word. |
| `--min-len N` | `1` | Skip words shorter than N characters. |
| `--unique` | `false` | Print the unique word total only. |

File arguments are read in order; `-` means standard input. The standard
`flag` package stops parsing at the first non-flag argument, so keep flags
in front: `./wcgo --top 5 -`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Report written. |
| `1` | A file could not be opened or read. |
| `2` | Bad flag value, or no input file given. |

## Sample input and output

```sh
ssh -G web1 | ./wcgo --top 3 -
```

```
 1  web1                    9
 2  ssh                     3
 3  host                    2

words   38      unique  17
```

## Notes

`--top 0` prints every word, which helps when piping the report into `head`
or `sort`. Words keep interior punctuation, so `web1.internal` stays a single
entry while surrounding punctuation is trimmed.

## Tests

```sh
go vet ./...
go test ./...
```

Source: https://github.com/ins-oeqF1/wcgo
