#!/bin/bash
#curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[0].name' | awk '{print "\"" $0 "\"$"}'
#echo "Batman"

name=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.name=="Batman") | .name')

echo "\"$name\"$"
# If "Batman" found, output it with quotes and $ at the end, else empty
if [ -n "$name" ]; then
  echo "\"$name\"$"
else
  echo "\"\"$"
fi