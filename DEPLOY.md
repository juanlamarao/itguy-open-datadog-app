``` bash
cd /mnt/c/Users/olive/OneDrive/Documentos/Code/projects/itguy-open-datadog-app

npm install
npm run dev

mage -v build:linux

find dist -type f | sort | grep -E 'linux|gpx|plugin.json'

docker compose up
```