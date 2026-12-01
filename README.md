# aoc-2026

Run the downloader with Bash and curl (Git Bash or WSL on Windows):

```sh
./download-input.sh 1
```

It saves the 2026 puzzle input to `day1/input.txt` and skips the request if
the file already exists.

The script checks `AOC_SESSION`, then `~/.aoc-2026/session`. If it needs
a new token, it prompts for the value of the `session` cookie from
`adventofcode.com`. The prompt hides your input and saves the token after a
successful download. For unattended runs, use the saved token or set
`AOC_SESSION`.
