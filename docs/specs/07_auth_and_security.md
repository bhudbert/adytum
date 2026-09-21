# Spécification Technique : Authentification, Sécurité & Contrôle d'Appareils

Fiche de référence du module de sécurité, d'authentification et de contrôle d'accès (`internal/shared/auth`).

---

## 1. Objectif Métier et Responsabilités

Le module **Auth & Security** assure la protection périmétrique stricte de l'application Adytum (interfaces Web HTMX et terminaux TUI Bubble Tea) contre tout accès non sollicité, même en environnement réseau exposé ou partagé.

### Responsabilités principales :
- **Double Barrière de Protection** :
  1. **Contrôle Matériel (Device Whitelisting)** : Seules les machines préalablement inscrites et validées (`authorized_devices`) peuvent interagir avec le serveur.
  2. **Authentification Forte Utilisateur** : Vérification des identifiants et mot de passe hashé en Argon2id / bcrypt.
- **Sessions Éphémères en Cookie de Session (`adytum_session`)** :
  - Absence délibérée d'attributs `Max-Age` et `Expires` sur le cookie HTTP : le cookie est un cookie de session mémoire automatiquement purgé par le navigateur dès sa fermeture.
  - Expiration glissante en base de données : invalidation automatique après 2 heures d'inactivité.
  - Aucun jeton JWT exposé côté client : toute la validation est opaque et stockée côté serveur (`user_sessions`).
- **Interception Transparente des Requêtes Non Authentifiées & Support HTMX** :
  - Requêtes de navigation classique : redirection HTTP `303 See Other` vers `/login`.
  - Requêtes partielles HTMX (`HX-Request: true`) : renvoi immédiat de l'en-tête `HX-Redirect: /login` pour forcer le basculement plein écran du navigateur vers le formulaire de connexion.
- **Whitelist d'Exemption Minimale** : Seules les ressources statiques (`/static/*`), le point de santé (`/healthz`) et les routes d'échange de synchronisation M2M (`/api/v1/sync/*`) contournent le middleware de session utilisateur.

---

## 2. Schéma SQL Exhaustif

### 2.1 Comptes Utilisateurs (`user_accounts`)

```sql
CREATE TABLE IF NOT EXISTS user_accounts (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_users_username ON user_accounts(username);
```

### 2.2 Appareils et Terminaux Autorisés (`authorized_devices`)

```sql
CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
```

### 2.3 Sessions Utilisateurs Actives (`user_sessions`)

```sql
CREATE TABLE IF NOT EXISTS user_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES authorized_devices(id) ON DELETE SET NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
```

---

## 3. Contrats de Domaine Go

### 3.1 Entités Métier (`internal/shared/auth/domain`)

```go
type User struct {
    ID           string    `json:"id"`
    Username     string    `json:"username"`
    PasswordHash string    `json:"-"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type Device struct {
    ID            string     `json:"id"`
    Name          string     `json:"name"`
    DeviceKeyHash string     `json:"-"`
    IsTrusted     bool       `json:"is_trusted"`
    LastSeenAt    *time.Time `json:"last_seen_at,omitempty"`
    CreatedAt     time.Time  `json:"created_at"`
}

type Session struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    DeviceID  *string   `json:"device_id,omitempty"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 3.2 Interfaces des Repositories

```go
type UserRepository interface {
    GetByUsername(ctx context.Context, username string) (*User, error)
    GetByID(ctx context.Context, id string) (*User, error)
    Create(ctx context.Context, user *User) error
}

type DeviceRepository interface {
    GetByKeyHash(ctx context.Context, keyHash string) (*Device, error)
    RegisterDevice(ctx context.Context, device *Device) error
    UpdateLastSeen(ctx context.Context, deviceID string, seenAt time.Time) error
}

type SessionRepository interface {
    Create(ctx context.Context, session *Session) error
    GetByID(ctx context.Context, id string) (*Session, error)
    Delete(ctx context.Context, id string) error
    DeleteExpired(ctx context.Context) error
    Touch(ctx context.Context, id string, newExpiresAt time.Time) error
}
```

---

## 4. Matrice des Routes HTTP, Endpoints HTMX et Commandes TUI

| Méthode | Route / URL | Type / Rendu | Rôle et Comportement |
| :--- | :--- | :--- | :--- |
| `GET` | `/login` | Page HTML (`login`) | Formulaire de connexion utilisateur |
| `POST` | `/login` | Redirect `303` | Vérification identifiants et émission cookie `adytum_session` |
| `POST` | `/logout` | Redirect `303` | Révocation en base de la session et purge du cookie |
| `GET` | `/auth/device-enroll` | Page HTML | Formulaire d'association d'une clé machine pour nouvel appareil |
| `POST` | `/auth/device-enroll` | Redirect `303` | Validation de la clé et création du cookie persistant `adytum_device` |
| `GET` | `/healthz` | Texte brut (`ok`) | Healthcheck système (exemption totale d'authentification) |
| `GET` | `/static/*` | Fichiers statiques | CSS, JS, images publiques (exemption d'authentification) |

---

## 5. Règles Métier Strictes et Invariants

1. **Cycle de Vie et Invalidation du Cookie de Session** :
   - Le cookie `adytum_session` est configuré avec `HttpOnly: true`, `SameSite: http.SameSiteLaxMode` et **sans `Max-Age` ni `Expires`**.
   - Si la session expire en base de données (> 2h sans requête), le middleware purge immédiatement le cookie du client en envoyant `Max-Age: -1` et redirige vers `/login`.

2. **Routage et Interception HTMX (`HX-Redirect`)** :
   - Toute requête non authentifiée comportant l'en-tête `HX-Request: true` reçoit obligatoirement une réponse `200 OK` avec l'en-tête de réponse `HX-Redirect: /login`.
   - Évite qu'une page de login complète ne vienne s'injecter sous forme de fragment dans un conteneur partiel (ex. un tableau ou une modale).

3. **Validation de l'Appareil Autorisé (Device Whitelisting)** :
   - La clé de machine transmise (via header `X-Device-Key`, cookie `adytum_device` ou query `?device_key=`) est hashée en SHA-256 avant comparaison avec `authorized_devices.device_key_hash`.
   - Si la clé est manquante ou invalide : code HTTP `403 Forbidden` bloquant avec affichage du template d'appareil non autorisé (`unauthorized_device`).

---

## 6. Procédures Opérationnelles : Scripts d'Enrôlement Machine et Utilisateur

Pour simplifier et sécuriser l'administration hors-ligne ou initiale, deux scripts bash autonomes sont fournis à la racine du dépôt sous `scripts/`.

### 6.1 Enrôlement d'une Machine (`scripts/add-device.sh`)

Ce script permet d'autoriser une machine physique ou virtuelle dans la table `authorized_devices`.

#### Fonctionnement interne :
1. **Détection d'environnement** : Lit automatiquement `../../.env.dev` (ou le fichier passé en paramètre), extrait le moteur (`DB_DRIVER=postgres` ou `sqlite`).
   - Pour **PostgreSQL** : injecte via `podman exec` dans le conteneur cible ou via `psql` avec `DATABASE_URL`.
   - Pour **SQLite** : utilise `sqlite3` CLI ou un script Go éphémère (`modernc.org/sqlite`).
2. **Génération de la clé** : Si non fournie en argument, génère une clé pseudo-aléatoire cryptographique (hex 48 caractères via `openssl rand -hex 24` ou `/dev/urandom`).
3. **Calcul d'empreinte** : Calcule le hash SHA-256 de la clé secrète. Seul le hash est stocké en base (`device_key_hash`), la clé brute ne réside jamais en clair sur le serveur.
4. **Enregistrement SQL** : Insère l'appareil avec un UUID unique et `is_trusted = true`.

#### Syntaxe et Exemples :

> [!IMPORTANT]
> Le fichier d'environnement est **strictement obligatoire**. Si aucun fichier d'environnement n'est fourni, le script s'arrête immédiatement en erreur avec le code de retour `1`.

```bash
# 1. Mode interactif (environnement spécifié, saisie guidée du nom, génération automatique de clé)
./scripts/add-device.sh .env

# 2. Mode avec nom explicite (génération automatique de clé)
./scripts/add-device.sh .env "Clockwork uConsole"

# 3. Mode avec nom et clé secrète personnalisée
./scripts/add-device.sh .env "Laptop Dev" "ma_cle_secrete_ultra_robuste_123"

# 4. Ciblage d'un autre fichier d'environnement (ex: environnement de recette)
./scripts/add-device.sh .env.rec "Serveur Test"
./scripts/add-device.sh --env .env.rec "Machine Recette"
```

#### Configuration côté client (Terminal & Web) :
- **Terminal / Client TUI (ex: Clockwork Pi, laptop)** :
  ```bash
  # Enregistrement permanent dans le home utilisateur
  echo "<CLE_SECRETE>" > ~/.adytum_device
  chmod 600 ~/.adytum_device

  # Ou export temporaire dans la session shell courante
  export DEVICE_KEY="<CLE_SECRETE>"
  ./scripts/start-tui.sh .env
  ```
- **Navigateur Web** :
  - Accéder directement à l'URL d'enrôlement :
    `http://<serveur>:<port>/login?device_key=<CLE_SECRETE>`
  - Ou saisir la clé directement dans le formulaire de l'écran d'alerte **"Machine non reconnue"** (`/auth/device-enroll`). Le cookie de machine `adytum_device` est alors automatiquement déposé.

---

### 6.2 Création et Mise à Jour de Compte Utilisateur (`scripts/add-user.sh`)

Ce script permet d'administrer les identifiants d'accès (`user_accounts`).

#### Fonctionnement interne :
1. **Détection d'environnement** : Détermine le driver PostgreSQL ou SQLite à partir des variables d'environnement chargées depuis le fichier fourni.
2. **Saisie du mot de passe** : En mode interactif, invite avec masquage de saisie et confirmation (`read -rsp`).
3. **Hachage sécurisé bcrypt** : Calcule le hash avec coût 10 (`bcrypt.DefaultCost`) en privilégiant le compilateur Go natif du dépôt (`golang.org/x/crypto/bcrypt`), avec repli sur `python3-bcrypt` ou `htpasswd`.
4. **Idempotence & Upsert** :
   - Si l'utilisateur n'existe pas : exécute un `INSERT INTO user_accounts`.
   - Si l'utilisateur existe déjà : exécute un `UPDATE user_accounts SET password_hash=...` sans modifier son identifiant UUID d'origine ni corrompre ses sessions existantes.

#### Syntaxe et Exemples :

> [!IMPORTANT]
> Le fichier d'environnement est **strictement obligatoire**. Si aucun fichier d'environnement n'est fourni, le script s'arrête immédiatement en erreur avec le code de retour `1`.

```bash
# 1. Mode interactif sécurisé (demande username puis mot de passe masqué avec confirmation)
./scripts/add-user.sh .env

# 2. Mode avec nom d'utilisateur spécifié (demande le mot de passe de manière masquée)
./scripts/add-user.sh .env bruno

# 3. Mode non-interactif complet (utile pour scripts d'automatisation CI/Dev)
./scripts/add-user.sh .env bruno "MonMotDePasseSecret123!"

# 4. Ciblage d'un autre fichier d'environnement
./scripts/add-user.sh .env.rec admin "AdminPass456!"
./scripts/add-user.sh --env=.env.rec operator
```

