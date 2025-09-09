#!/bin/bash
curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[0].name' | awk '{print "\"" $0 "\"$"}'
echo '"aokutu"$'