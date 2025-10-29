#!/usr/bin/env bash

API_KEY="$YOUTUBE_API_KEY"
BASE_URL='https://www.googleapis.com/youtube/v3/'

PLAYLIST_SEARCH='playlistItems?playlistId='
VIDEO_SEARCH='videos?id='
KEY_PARAM="&key=$API_KEY"
CONTENT_DETAILS='&part=contentDetails'
MAX_RESULTS='&maxResults=50'

# returns query response ran through a jq -r filter
# processing all pages for a paginated response
# $1 = query to run
# $2 = jq filter

get_all() {
    QUERY="$1"
    FILTER="$2"

    NEXT=""
    TOKEN=""

    while [ "$TOKEN" != "null" ]; do
        RESPONSE=$(curl -s "${QUERY}${NEXT}")
        if [ -z "$RESPONSE" ]; then
            return 1
        fi

        echo "$RESPONSE" | jq -r "$FILTER"

        TOKEN=$(echo "$RESPONSE" | jq -r '.nextPageToken')
        NEXT="&pageToken=${TOKEN}"
    done
}

# returns the given string if nonempty otherwise returns 0
 
val_or_zero() {
    if [ -n "$1" ]; then
        echo "$1"
    else
        echo "0"
    fi
}

# takes an iso-8601 Duration and returns the total seconds

duration_seconds() {
    while read DURATION; do
        D=$(val_or_zero $(echo "$DURATION" | sed -n -r 's/^.*[A-Z]([0-9]+)D.*$/\1/p'))
        H=$(val_or_zero $(echo "$DURATION" | sed -n -r 's/^.*[A-Z]([0-9]+)H.*$/\1/p'))
        M=$(val_or_zero $(echo "$DURATION" | sed -n -r 's/^.*[A-Z]([0-9]+)M.*$/\1/p'))
        S=$(val_or_zero $(echo "$DURATION" | sed -n -r 's/^.*[A-Z]([0-9]+)S.*$/\1/p'))

        echo "${D} * 24 * 3600 + ${H} * 3600 + ${M} * 60 + ${S}" | bc
    done
}

# Extract the playlist ID from URL in clipboard

PLAYLIST_ID=$(xclip -o | sed -n -r 's/^.*youtube\.com.*\?.*list=(.*)(&.*)?$/\1/p')
if [ -z "$PLAYLIST_ID" ]; then
    notify-send 'ERROR' 'Failed to extract playlist ID'
    exit
fi

# get all video IDs for videos in the playlist

PLAYLIST_QUERY="$BASE_URL$PLAYLIST_SEARCH$PLAYLIST_ID$KEY_PARAM$CONTENT_DETAILS"

VIDEO_IDS=$(get_all "$PLAYLIST_QUERY$MAX_RESULTS" \
                    '[.items[].contentDetails.videoId] | join("\n")')
if [ -z "$VIDEO_IDS" ]; then
    notify-send 'ERROR' 'Failed to obtain playlist videos'
    exit
fi

# get all video durations and add them together
# youtube API limits us to batches of 50

process_videos() {
    while read IDS; do
        get_all "$BASE_URL$VIDEO_SEARCH$IDS$KEY_PARAM$CONTENT_DETAILS" \
            '[.items[].contentDetails.duration] | join("\n")' 
    done
}

SECS=$(echo "$VIDEO_IDS" | xargs -n 50 echo \
        | tr ' ' ',' \
        | process_videos \
        | duration_seconds \
        | paste -s -d '+' \
        | bc)
if [ -z "$SECS" ]; then
    notify-send 'ERROR' 'Failed to obtain video durations'
    exit
fi

# create the desired time string and send it

TIME=$(printf '%d Hours %d Minutes %d Seconds' $((SECS/3600)) \
                                               $((SECS%3600/60)) \
                                               $((SECS%60)))

notify-send 'Total Runtime' "$TIME"
