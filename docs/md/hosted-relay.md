---
id: hosted-relay
title: Use the Hosted Relay
sidebar_position: 1.5
---

# Use the Hosted Relay

The public relay at `https://foundryrestapi.com` is a relay server that the project runs for you. You install nothing but the Foundry module. This page goes from no account to the first API call.

To run the relay on your own machine, see [Host Your Own Relay](./installation).

## Before you start

- Foundry VTT version 12, 13 or 14.
- A Foundry user with the **Gamemaster** role. Only a Gamemaster can pair a world.
- A browser that can reach `https://foundryrestapi.com`. Your Foundry server does not have to be reachable from the internet. The module runs in your browser and opens the connection to the relay from there.

## Steps

1. **Make an account.** Open [https://foundryrestapi.com](https://foundryrestapi.com), click **Sign Up**, and enter an email and a password. The password must have 8 characters or more, with an uppercase letter, a lowercase letter and a number.

2. **Verify your email.** The relay sends a mail with a link. Open the link. Your keys and your worlds do not work before you do this step.

3. **Install the module.** In the Foundry setup screen, open **Add-on Modules**, click **Install Module**, and paste this manifest URL:

    ```
    https://github.com/ThreeHats/foundryvtt-rest-api/releases/latest/download/module.json
    ```

4. **Enable the module.** Start your world as a Gamemaster. Open **Game Settings**, then **Manage Modules**, and enable **Foundry REST API**.

5. **Pair the world.** Pairing connects this world and this browser to your relay account.
    1. Open **Game Settings**, then **Configure Settings**.
    2. In the **REST API Connection** row, click **Manage Connection**.
    3. Make sure that the **Relay** line shows `wss://foundryrestapi.com`. This is the default.
    4. Click **Pair**. A new browser tab opens the relay dashboard.
    5. Log in if the dashboard asks, then click **Approve Pairing**.
    6. Go back to Foundry and click **Reload**.

    If the browser blocks the new tab, click the link to the approval page in the Foundry dialog. You can also use a pairing code. See [First-time pairing](./foundry-module#first-time-pairing).

6. **Make sure that the world is connected.** On the relay dashboard, the **Connected Worlds** card shows your world.

7. **Make a scoped API key.** A scoped key is an API key that can call only the parts of the API that you select.
    1. On the dashboard, open **API Keys**.
    2. Click **+ Create Scoped Key**.
    3. Enter a name. The form selects the default read scopes. Keep them: the first call needs `clients:read`.
    4. Copy the key. The dashboard shows it one time only.

8. **Send the first API call:**

    ```bash
    curl "https://foundryrestapi.com/clients" \
      -H "x-api-key: YOUR_SCOPED_KEY_HERE"
    ```

    The answer lists your world with `"isOnline": true`. [Your First API Call](./first-api-call) explains the answer and the `clientId`.

If your app is for other people, it can ask each user for a key and the user approves it on the dashboard. See [Scoped API Keys](./scoped-keys#creating-a-scoped-key).

## Limits and the paid plan

| | Free plan | Paid plan |
|---|-----------|-----------|
| Requests in one month | 20,000 for the account | No limit |
| Requests in one minute | 300 for each API key | 300 for each API key |
| Headless sessions | Not available | Not available |

- HTTP requests and the request actions on the `/ws/api` WebSocket count together.
- The **Dashboard** page shows the number of requests of this month.
- When the monthly limit is reached, each request gets `429` with the message "Monthly API request limit reached". The count starts again at the start of the next month.
- To get the paid plan, click **Upgrade** on the **Dashboard** page. The button shows the price.
- A relay that you host has no monthly limit. See [Host Your Own Relay](./installation).

## When the world is offline

The relay sends each API call to the module in the browser of a Gamemaster. Thus the API works only while a Gamemaster has the world open in a paired browser.

- When no Gamemaster has the world open, a request gets `404` with "Invalid client ID" (or "No connected Foundry clients found" when the request has no `clientId`), and `GET /clients` shows the world with `"isOnline": false`.
- A player in the world is not sufficient. An Assistant Gamemaster is not sufficient.
- Keep one Gamemaster browser tab open on the world while your app must work.

The public relay cannot open the world for you. A relay that you host can: it starts a browser with no window when a request comes for an offline world. See [Headless Sessions and Auto-Start](./headless-sessions).

## If it does not work

| Symptom | Cause and correction |
|---------|----------------------|
| `GET /clients` gives `"total": 0` | The world is not paired with this account. Do step 5 again, and make sure that you approve the pairing with the account that owns the key |
| The world shows `"isOnline": false` | No Gamemaster has the world open in a paired browser. See [When the world is offline](#when-the-world-is-offline) |
| `401` | The key is wrong, or the request does not send it in the `x-api-key` header |
| `403` | The key does not have the scope of the route, or the email address of the account is not verified. Read the message in the answer. Edit the key on the **API Keys** page, or verify the address |
| `429` | A limit is reached. See [Limits and the paid plan](#limits-and-the-paid-plan) |
| The world asks for a new pairing after each pairing | The email of the account is not verified. Do step 2 |
| "REST API: Connected through another GM's browser." | A different Gamemaster holds the connection of this world. This is correct. See [Single connection per world](./foundry-module#single-connection-per-world) |
