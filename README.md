# Monitoring app

Outil de monitoring de site web, écrit en Go. Il interroge votre site à l'intervalle de temps que vous définissez et affiche son statut.

## Prérequis

- Git
- Docker avec Docker Compose

## Installation

```bash
git clone https://github.com/kingcrud12/monitoring_app.git
cd monitoring_app
docker compose build
```

## Utilisation

```bash
docker compose run --rm monitor <url> [intervalle]
```

Exemple :

```bash
docker compose run --rm monitor https://example.com 10s
```

- `url` : adresse du site, avec `https://` ou `http://`
- `intervalle` (optionnel) : temps d'attente entre deux vérifications, par exemple `10s`, `5m` ou `1h`. Par défaut : `10s`

Arrêtez la surveillance avec `Ctrl+C`.

## Surveillance en arrière-plan

Définissez l'URL et l'intervalle dans `compose.yaml` :

```yaml
command: ["https://example.com", "10s"]
```

Puis :

```bash
docker compose up --build -d     # démarrer
docker compose logs -f monitor   # suivre les résultats
docker compose down              # arrêter
```
