# eachline

## Installation

```sh
go install github.com/akm/eachline@latest
```

## Usage

```sh
$ echo -e "a\nb\nc" | eachline base64 > encoded.txt
```

```sh
$ cat encoded.txt | eachline -n base64 -d
```
