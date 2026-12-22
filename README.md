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

## Déploiement automatique (GitHub Actions)

Chaque push sur `main` déclenche `.github/workflows/deploy.yml` :

1. `go vet` + `go test`
2. build de l'image et publication sur `ghcr.io/kingcrud12/monitoring_app` (tags `latest` et SHA du commit)
3. connexion SSH au VPS, envoi de `docker-compose.prod.yaml`, `docker compose pull && up -d`
4. vérification que le conteneur tourne

### Secrets à définir dans le dépôt

| Nom | Contenu |
| --- | --- |
| `SSH_KEY` | clé privée de déploiement (contenu complet du fichier, sans passphrase) |
| `SSH_HOST` | IP ou nom d'hôte du VPS |
| `SSH_USER` | utilisateur SSH, membre du groupe `docker` |
| `SSH_KNOWN_HOSTS` | sortie de `ssh-keyscan -H <host>` |

### Variables optionnelles (onglet Variables)

| Nom | Défaut |
| --- | --- |
| `REMOTE_DIR` | `/opt/apps/monitoring_app` |
| `SSH_PORT` | `22` |
| `MONITOR_URL` | `https://tickeazy.fr` |
| `MONITOR_INTERVAL` | `10s` |

### Rollback

Sur le VPS, dans `REMOTE_DIR`, remplacer `MONITOR_IMAGE` dans `.env` par le SHA voulu puis `docker compose up -d`.
