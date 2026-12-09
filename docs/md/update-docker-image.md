---
id: update-docker-image
title: Update Docker Image
sidebar_position: 13
---

# Maintenance and updates of the docker image

:::warning Update from 3.x to 4.0.0
Before the first update to 4.0.0, do the steps in [Migrating to 4.0.0](./migration-v4#steps-for-self-hosters). Make a backup of the database first: the first 4.0 start changes it, and you cannot undo the change. `docker compose pull` keeps your old compose file, which has no `FOUNDRY_URL_ALLOWLIST` line.
:::

## 1. Stop the docker image

`docker compose -f docker-compose.local.yml down`

(If you use the Postgres setup, replace `docker-compose.local.yml` with `docker-compose.postgres.yml` in every command.)

## 2. Docker image update

Pull the latest image:
`docker compose -f docker-compose.local.yml pull`

## 3. Optional remove docker images

List all docker images so far pulled:
`docker images -a`

Remove pulled images with the image id:
`docker rmi [image_ID]`

- Probably the best idea is to keep allways two versions. The latest one you pulled and the version   
which you have been running on. That way you can allways easily revert to the last working version.
You can differentiate by the timestamp you pulled your images

## 4. Restart the docker image

Start the latest image DETACHED
`docker compose -f docker-compose.local.yml up -d`

To read the log after the restart, see [Read and limit the log](./installation#read-and-limit-the-log).
