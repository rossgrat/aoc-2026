#!/usr/bin/env bash
set -euo pipefail

die() { printf '%s\n' "$*" >&2; exit 1; }

if [[ $# != 1 || ! $1 =~ ^[+]?0*([1-9]|1[0-9]|2[0-5])$ ]]; then
    printf 'Usage: %s DAY (1-25)\n' "${0##*/}" >&2
    exit 2
fi
day=${BASH_REMATCH[1]}
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
input="day$day/input.txt"
if [[ -e $input || -L $input ]]; then
    echo "$input already exists"
    exit 0
fi

umask 077
mkdir -p "day$day"
temp=$(mktemp "day$day/.input.XXXXXX")
cache_tmp=
trap 'rm -f -- "$temp" ${cache_tmp:+"$cache_tmp"}' EXIT
cache="$HOME/.aoc-2026/session"

for source in environment cache prompt; do
    case $source in
        environment) token=${AOC_SESSION:-} ;;
        cache)
            [[ -f $cache ]] || continue
            token=$(<"$cache")
            ;;
        prompt)
            [[ -t 0 ]] || die "Set AOC_SESSION or run in a terminal to enter an AoC session cookie."
            IFS= read -r -s -p 'Paste your AoC session cookie (hidden): ' token
            printf '\n' >&2
            [[ -n $token ]] || die "No session entered."
            ;;
    esac
    [[ -n $token ]] || continue
    if [[ $token == *[[:space:]]* ]]; then
        [[ $source != prompt ]] || die "The AoC session cookie contains whitespace."
        continue
    fi

    result=$(printf 'Cookie: session=%s\n' "$token" |
        curl -q --silent --show-error --max-time 30 --header @- --output "$temp" \
            --write-out '%{http_code} %{content_type}' "https://adventofcode.com/2026/day/$day/input")
    mime=${result#* }
    case ${result%% *} in
        200)
            [[ ${mime%%;*} == text/plain && -s $temp ]] || die "AoC did not return a nonempty plain-text input."
            ;;
        302|303|307|308|400|401|403)
            [[ $source != prompt ]] || die "AoC rejected the session cookie."
            continue
            ;;
        *) die "Could not download day $day (HTTP $result)." ;;
    esac
    break
done

if [[ $source == prompt ]]; then
    if ! { mkdir -p "${cache%/*}" && cache_tmp=$(mktemp "${cache%/*}/.session.XXXXXX") &&
        printf '%s' "$token" > "$cache_tmp" && mv -f -- "$cache_tmp" "$cache"; }; then
        printf 'Could not save the session for next time.\n' >&2
    fi
fi

if ln "$temp" "$input"; then
    echo "Downloaded $input"
elif [[ -f $input ]]; then
    echo "$input already exists"
else
    exit 1
fi
