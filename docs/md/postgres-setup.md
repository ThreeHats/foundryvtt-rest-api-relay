---
id: postgres-setup
title: Postgres Setup
sidebar_position: 11
---

# PostgreSQL Setup for Foundry REST API Relay

This setup keeps persistent data in PostgreSQL instead of the default SQLite database.

## Quick Start

There is no separate migration or seed command. The relay creates and updates the schema itself at every startup, on PostgreSQL and on SQLite.

The steps need the compose file in the current folder. If you did not clone the repository, download the file:

```bash
curl -O https://raw.githubusercontent.com/ThreeHats/foundryvtt-rest-api-relay/main/docker-compose.postgres.yml
```

For the requirements, the accounts, HTTPS and the log, see [Host Your Own Relay](./installation). Use `docker-compose.postgres.yml` in each command of that page.

1. **Optional: set your own database password.** Do this before the first start. Put the password in a `.env` file next to the compose file:
   ```bash
   echo "POSTGRES_PASSWORD=$(openssl rand -hex 32)" >> .env
   ```

   Without `POSTGRES_PASSWORD`, the password is `postgres`. Compose puts the value into the `DATABASE_URL` of the relay, thus use only letters and digits. PostgreSQL applies the value only when it creates the data volume. If you already have a database, see [Change the database password](#change-the-database-password).

2. **Start the services:**
   ```bash
   docker compose -f docker-compose.postgres.yml up -d
   ```

   Compose starts PostgreSQL first. The relay container waits for the database healthcheck, then runs the migrations and listens on port `3010`.

3. **Check the logs:**
   ```bash
   docker compose -f docker-compose.postgres.yml logs -f relay
   ```

## Full Setup Steps

```bash
# 1. Optional, before the first start only: set your own database password
echo "POSTGRES_PASSWORD=$(openssl rand -hex 32)" >> .env

# 2. Start PostgreSQL first and wait for it to be ready
docker compose -f docker-compose.postgres.yml up -d db

# 3. Confirm the database is healthy (the healthcheck reports the status)
docker compose -f docker-compose.postgres.yml ps

# 4. Start the relay service. It runs the migrations at startup
docker compose -f docker-compose.postgres.yml up -d relay

# 5. View logs to confirm everything is working
docker compose -f docker-compose.postgres.yml logs -f relay
```

## PostgreSQL versions

The compose file uses the `postgres:16` image. The tests of each release run on PostgreSQL 16 and 17. Other versions are not tested.

To run the test harness on a different version, set `POSTGRES_IMAGE_TAG`. See [Testing](./testing).

## Secrets

The relay needs `CREDENTIALS_ENCRYPTION_KEY` and `ADMIN_JWT_SECRET`. If you do not set them, the relay generates both at first startup and writes them to `/app/data/.secrets.env` (mode 0600) inside the mounted `./data` volume. They survive a restart.

Keep `CREDENTIALS_ENCRYPTION_KEY` stable. A rotation makes all stored Foundry credentials permanently unreadable.

To set them yourself, put them in a `.env` file next to the compose file:

```bash
echo "CREDENTIALS_ENCRYPTION_KEY=$(openssl rand -hex 32)" >> .env
echo "ADMIN_JWT_SECRET=$(openssl rand -base64 32)" >> .env
```

## Database Credentials

- **Database:** `foundryvtt_relay`
- **Username:** `postgres`
- **Password:** the value of `POSTGRES_PASSWORD` in `.env`. The default is `postgres`.
- **Host:** `localhost` (from host machine) or `db` (from within Docker network)
- **Port:** `5432`

Docker publishes the database port on `127.0.0.1` only. Thus `psql` on the host can connect, and other machines cannot:

```bash
psql "postgres://postgres:<POSTGRES_PASSWORD>@localhost:5432/foundryvtt_relay"
```

Each user and each process on the host can reach that port. With the default password, each of them can log in. Set your own password if the host has users or services that you do not trust.

Do not change the port to `5432:5432`. Docker publishes a port past the host firewall, thus that form opens the database to the network. To reach the database from a different machine, use an SSH tunnel:

```bash
ssh -L 5432:127.0.0.1:5432 user@relay-host
```

## Change the database password

PostgreSQL applies `POSTGRES_PASSWORD` only when it creates the data volume. Thus a new value in `.env` does not change the password of a database that already exists, and the relay then cannot connect. Change the password in the database first:

1. Set the new password in the database. Replace `<value>` with a new password of letters and digits (`openssl rand -hex 32` gives one):
   ```bash
   docker compose -f docker-compose.postgres.yml exec db \
     psql -U postgres -c "ALTER USER postgres PASSWORD '<value>';"
   ```
2. Put the same value in `.env`: `POSTGRES_PASSWORD=<value>`
3. Start the stack again, thus the relay gets the new `DATABASE_URL`: `docker compose -f docker-compose.postgres.yml up -d`

## Update from a release before 4.0.0

The compose file of 4.0.0 publishes the database port on `127.0.0.1` only. Before 4.0.0, the port was open on every network interface. No other step is necessary: an existing database keeps its password `postgres`, and the stack starts with no `POSTGRES_PASSWORD`.

If the database port was open to the Internet with that password, examine the database for rows that you did not make, regenerate your API keys, and change the password with the steps above.

## Admin User Setup

To create an admin user, set two environment variables before you start the relay. Put them in the `.env` file that the compose file reads:

```bash
ADMIN_EMAIL=your@email.com
ADMIN_PASSWORD=your-secure-password
```

At startup the relay creates this user with the `admin` role. If the email already exists, the relay promotes that user to `admin` instead. If you do not set these variables, the relay creates no admin user. [Admin Panel](./admin-panel) tells how to open and use the panel. Users can register at the website (e.g., `https://your-relay-server.com`) unless `DISABLE_REGISTRATION=true`.

## Environment Variables

You can customize the PostgreSQL setup by modifying the environment variables in `docker-compose.postgres.yml`:

```yaml
# Database configuration
- POSTGRES_DB=foundryvtt_relay              # Database name
- POSTGRES_USER=postgres                    # Database user
- POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-postgres}  # Database password, from .env

# Relay configuration
- DB_TYPE=postgres
- DATABASE_URL=postgres://postgres:${POSTGRES_PASSWORD:-postgres}@db:5432/foundryvtt_relay
```

If you change the database name or the user, change them in `DATABASE_URL` too.

## Stopping and Cleanup

```bash
# Stop services
docker compose -f docker-compose.postgres.yml down

# Stop and remove all data (WARNING: This deletes all data!)
docker compose -f docker-compose.postgres.yml down -v
```

## Troubleshooting

### Database Connection Errors
If you see connection errors, make sure:
1. PostgreSQL runs: `docker compose -f docker-compose.postgres.yml ps`
2. The database is healthy: check the healthcheck status
3. Wait longer for PostgreSQL to start completely

If the relay log shows `password authentication failed`, the password in `.env` is not the password of the database. See [Change the database password](#change-the-database-password).

### Reinitialize Database
To reset the database, delete its volume and start again. The relay then recreates the schema at startup.
```bash
# Stop services
docker compose -f docker-compose.postgres.yml down

# Remove the database volume (WARNING: Deletes all data!)
# The name starts with the name of the folder that holds the compose file.
# "docker volume ls" shows the name.
docker volume rm foundryvtt-rest-api-relay_postgres_data

# Start again. The relay runs the migrations at startup
docker compose -f docker-compose.postgres.yml up -d
```

To reset the accounts and the schema together, also delete `./data`. That directory holds the generated secrets. Read the **Secrets** section above before you delete it.

## Data Persistence

A Docker volume holds all PostgreSQL data. Its name is the name of the folder that holds the compose file, then `_postgres_data`. In a clone of the repository, it is `foundryvtt-rest-api-relay_postgres_data`. The data stays available after container restarts and updates.

A backup of the `data` folder does not contain this database. To make a backup of it, use `pg_dump`:

```bash
docker compose -f docker-compose.postgres.yml exec -T db \
  pg_dump -U postgres foundryvtt_relay > relay-backup.sql
```

Keep a copy of `data/.secrets.env` with it.
