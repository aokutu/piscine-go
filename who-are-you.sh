name=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r 'map(select(.name=="Batman")) | .[0].name')

# Optional cleanup
name=$(echo "$name" | tr -d '\r\n')

echo "\"$name\""
