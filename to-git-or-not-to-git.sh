name=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .name')
printf "%s\n" "$name"
power=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .powerstats.power')
printf  "%s\n" "$power"
gender=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .appearance.gender')

printf  "%s\n" "$gender"

