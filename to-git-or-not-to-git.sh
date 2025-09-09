name=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .name')
echo $name
power=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .powerstats.power')
echo $power
gender=$(curl -s https://learn.zone01kisumu.ke/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | .appearance.gender')
echo $gender

