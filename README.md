# logtail-merge

Tail several log files at once and print their lines in timestamp order. The
leading timestamp of each line is parsed with a few common layouts; lines
without one inherit the timestamp of the line above them.

go run . /var/log/app.log /var/log/worker.log --follow --format json

Flags: `--follow` keeps polling, `--interval 2s` sets the poll rate, `--format`
picks `text` or `json`. Exit code 1 means a file could not be read.

Source: https://github.com/opbasova8323/logtail-merge
