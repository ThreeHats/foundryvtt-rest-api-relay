<script lang="ts">
  import {
    createScopedKey,
    updateScopedKey,
    fetchKnownClients,
    fetchKnownUsers,
    fetchApiKeyNotificationSettings,
    updateApiKeyNotificationSettings,
    testApiKeyNotification,
  } from '../../lib/api';
  import type { ScopedKey, KnownClient, KnownUser } from '../../lib/types';
  import { headlessEnabled, relayScopes, loadServerConfig } from '../../lib/config';
  import { scopeGroups, scopeGroupsToShow, dangerDetails } from '../../lib/scopeDescriptions';
  import { toLocalInputValue, localInputToISO, isSameInputValue, readLimit, LIMIT_HINT } from '../../lib/time';

  interface Props {
    editKey?: ScopedKey | null;
    onSave: (createdKeyValue?: string) => void;
    onCancel: () => void;
  }

  let { editKey = null, onSave, onCancel }: Props = $props();

  let name = $state(editKey?.name ?? '');
  // A stored limit of 0 means no limit, thus the field is empty for it.
  const initialLimit = editKey?.monthlyLimit ? editKey.monthlyLimit.toString() : '';
  let monthlyLimit = $state<string | number | null>(initialLimit);
  let expiresAt = $state(toLocalInputValue(editKey?.expiresAt));
  let limitInput = $state<HTMLInputElement | null>(null);
  let expiresInput = $state<HTMLInputElement | null>(null);
  let endpointAllowlist = $state((editKey?.endpointAllowlist ?? []).join(', '));
  let endpointDenylist = $state((editKey?.endpointDenylist ?? []).join(', '));
  let scopesOpen = $state(!editKey);
  let notificationsOpen = $state(false);

  // ns* = the per-key notification settings, which exist in edit mode only.
  let nsLoaded = $state(false);
  let nsLoading = $state(false);
  let nsLoadError = $state('');
  let nsDiscordWebhookUrl = $state('');
  let nsNotifyEmail = $state('');
  let nsNotifyOnExecuteJs = $state(false);
  let nsNotifyOnMacroExecute = $state(false);
  let nsNotifyOnRateLimit = $state(false);
  let nsNotifyOnError = $state(false);
  let nsSmtpAvailable = $state(false);
  let nsTesting = $state(false);
  let nsMessage = $state('');
  let nsMessageType = $state<'success' | 'error'>('error');

  let selectedScopes = $state<Set<string>>(new Set(editKey?.scopes ?? []));
  let knownClients = $state<KnownClient[]>([]);
  let selectedClientIds = $state<Set<string>>(
    editKey?.scopedClientIds
      ? new Set(
          Array.isArray(editKey.scopedClientIds)
            ? editKey.scopedClientIds
            : (editKey.scopedClientIds as string).split(',').map((s: string) => s.trim()).filter(Boolean)
        )
      : new Set()
  );

  // Per-client user selection: clientId → userId (empty string = unrestricted)
  let selectedUserIds = $state<Record<string, string>>(
    editKey?.scopedUserIds
      ? { ...(editKey.scopedUserIds as Record<string, string>) }
      : {}
  );

  let knownUsersByClientId = $state<Record<string, KnownUser[]>>({});

  let message = $state('');
  let messageType = $state<'success' | 'error'>('error');
  let saving = $state(false);
  let defaultsApplied = $state(false);

  let isEdit = $derived(!!editKey);

  // A scope the relay serves but no group names still gets a checkbox,
  // so a new relay scope is never invisible here.
  let groupedScopes = $derived(new Set(Object.values(scopeGroups).flat()));
  let ungroupedScopes = $derived($relayScopes.all.filter(s => !groupedScopes.has(s)));

  let visibleScopeGroups = $derived([
    ...scopeGroupsToShow($headlessEnabled, editKey?.scopes ?? []),
    ...(ungroupedScopes.length > 0 ? [['Other', ungroupedScopes] as [string, string[]]] : []),
  ]);

  function toggleScope(scope: string) {
    if (selectedScopes.has(scope)) {
      selectedScopes.delete(scope);
    } else {
      selectedScopes.add(scope);
    }
    selectedScopes = new Set(selectedScopes);
  }

  function selectAll() {
    selectedScopes = new Set(visibleScopeGroups.flatMap(([, scopes]) => scopes));
  }

  function resetDefaults() {
    selectedScopes = new Set($relayScopes.default);
  }

  function clearAll() {
    selectedScopes = new Set();
  }

  async function loadUsersForClient(clientId: string) {
    const client = knownClients.find(c => c.clientId === clientId);
    if (!client) return;
    const r = await fetchKnownUsers(client.id);
    if (r.ok) {
      knownUsersByClientId = { ...knownUsersByClientId, [clientId]: r.data.users };
    }
  }

  // A key with a player for some of its worlds runs at GM level in the other
  // worlds. The form does not make such a key. A key that is already like this
  // can be saved while its worlds and its players stay as they were.
  const bindingKey = (clients: Iterable<string>, users: Record<string, string>) =>
    JSON.stringify([
      Array.from(clients).sort(),
      Object.entries(users).filter(([, v]) => v !== '').sort(([a], [b]) => a.localeCompare(b)),
    ]);
  const initialBinding = bindingKey(selectedClientIds, selectedUserIds);
  const worldsWithNoPlayer = $derived(
    Array.from(selectedClientIds).filter(id => !selectedUserIds[id])
  );
  const partialBinding = $derived(
    worldsWithNoPlayer.length > 0 &&
    worldsWithNoPlayer.length < selectedClientIds.size &&
    !(editKey && bindingKey(selectedClientIds, selectedUserIds) === initialBinding)
  );

  async function toggleKnownClient(clientId: string) {
    if (selectedClientIds.has(clientId)) {
      selectedClientIds.delete(clientId);
      const next = { ...selectedUserIds };
      delete next[clientId];
      selectedUserIds = next;
    } else {
      selectedClientIds.add(clientId);
      if (!knownUsersByClientId[clientId]) {
        await loadUsersForClient(clientId);
      }
    }
    selectedClientIds = new Set(selectedClientIds);
  }

  $effect(() => {
    loadKnownClients();
    if (isEdit && editKey && !nsLoaded) {
      loadNotificationSettings();
    }
  });

  // The catalog fills the "Other" group and "Reset to Defaults" for every key.
  // Only a new key starts with the default scopes.
  $effect(() => {
    loadServerConfig().then(() => {
      if (isEdit) return;
      const defaults = $relayScopes.default;
      if (defaultsApplied || defaults.length === 0) return;
      defaultsApplied = true;
      selectedScopes = new Set(defaults);
    });
  });

  async function loadNotificationSettings() {
    if (!editKey) return;
    nsLoading = true;
    nsLoadError = '';
    const result = await fetchApiKeyNotificationSettings(editKey.id);
    nsLoading = false;
    if (!result.ok) {
      nsLoadError = result.error;
      return;
    }
    nsDiscordWebhookUrl = result.data.discordWebhookUrl || '';
    nsNotifyEmail = result.data.notifyEmail || '';
    nsNotifyOnExecuteJs = result.data.notifyOnExecuteJs;
    nsNotifyOnMacroExecute = result.data.notifyOnMacroExecute;
    nsNotifyOnRateLimit = result.data.notifyOnRateLimit;
    nsNotifyOnError = result.data.notifyOnError;
    nsSmtpAvailable = result.data.smtpAvailable;
    nsLoaded = true;
  }

  async function handleTestNotification() {
    if (!editKey) return;
    nsTesting = true;
    nsMessage = '';
    // The form holds default values until the stored settings load. A save of
    // the defaults would erase the stored destinations.
    if (!nsLoaded) {
      nsTesting = false;
      nsMessage = 'The notification settings of this key did not load. Open the form again.';
      nsMessageType = 'error';
      return;
    }
    const saved = await updateApiKeyNotificationSettings(editKey.id, {
      discordWebhookUrl: nsDiscordWebhookUrl.trim(),
      notifyEmail: nsNotifyEmail.trim(),
      notifyOnExecuteJs: nsNotifyOnExecuteJs,
      notifyOnMacroExecute: nsNotifyOnMacroExecute,
      notifyOnRateLimit: nsNotifyOnRateLimit,
      notifyOnError: nsNotifyOnError,
    });
    if (!saved.ok) {
      nsTesting = false;
      nsMessage = saved.error;
      nsMessageType = 'error';
      return;
    }
    const result = await testApiKeyNotification(editKey.id);
    nsTesting = false;
    if (result.ok) {
      nsMessage = 'Test notification sent.';
      nsMessageType = 'success';
      setTimeout(() => { nsMessage = ''; }, 3000);
    } else {
      nsMessage = result.error;
      nsMessageType = 'error';
    }
  }

  async function loadKnownClients() {
    const result = await fetchKnownClients();
    if (result.ok) {
      knownClients = result.data.clients || [];
      for (const clientId of selectedClientIds) {
        if (!knownUsersByClientId[clientId]) {
          loadUsersForClient(clientId);
        }
      }
    }
  }

  const roleNames: Record<number, string> = { 0: 'None', 1: 'Player', 2: 'Trusted', 3: 'Assistant GM', 4: 'GM' };

  async function handleSubmit(e: Event) {
    e.preventDefault();

    if (!name.trim()) {
      message = 'Name is required.';
      messageType = 'error';
      return;
    }

    if (selectedScopes.size === 0) {
      message = 'Select at least one scope.';
      messageType = 'error';
      return;
    }

    const limit = readLimit(monthlyLimit, 'Monthly Limit', limitInput);
    if (!limit.ok) {
      message = limit.error;
      messageType = 'error';
      return;
    }
    // The browser gives an empty value for a date that is not complete.
    if (expiresInput?.validity?.badInput) {
      message = 'Expires At is not complete. Enter the date and the time, or clear the field for no expiry.';
      messageType = 'error';
      return;
    }

    if (partialBinding) {
      message = 'Select a player for each world of the key, or for no world. A world with no player gives the key GM level there.';
      messageType = 'error';
      return;
    }

    saving = true;
    message = '';

    const scopedUserIdsMap = Object.fromEntries(
      Object.entries(selectedUserIds).filter(([, v]) => v !== '')
    );

    const parsePatterns = (raw: string): string[] | null => {
      const patterns = raw.split(/[\s,]+/).map(s => s.trim()).filter(Boolean);
      return patterns.length > 0 ? patterns : null;
    };

    const body: Record<string, unknown> = {
      name: name.trim(),
      scopes: Array.from(selectedScopes),
      scopedClientIds: selectedClientIds.size > 0 ? Array.from(selectedClientIds) : null,
      scopedUserIds: Object.keys(scopedUserIdsMap).length > 0 ? scopedUserIdsMap : null,
      endpointAllowlist: parsePatterns(endpointAllowlist),
      endpointDenylist: parsePatterns(endpointDenylist),
    };

    // The update route keeps a field that the body does not have. Thus an
    // unchanged limit or expiry is not sent, and a save with no change cannot
    // alter the key. The expiry input holds no seconds, thus a conversion of
    // an unchanged value would move the stored instant.
    // The update route reads the limit as a JSON number, and null removes the
    // limit. The create route reads the limit as text.
    if (isEdit) {
      if (String(monthlyLimit ?? '').trim() !== initialLimit) body.monthlyLimit = limit.value;
      if (!isSameInputValue(expiresAt, editKey?.expiresAt)) body.expiresAt = localInputToISO(expiresAt);
    } else {
      if (limit.value !== null) body.monthlyLimit = String(limit.value);
      body.expiresAt = localInputToISO(expiresAt);
    }

    const result = isEdit
      ? await updateScopedKey(editKey!.id, body)
      : await createScopedKey(body);

    // The form holds default values until the stored settings load, thus only
    // loaded settings go back to the relay.
    if (result.ok && isEdit && editKey && nsLoaded) {
      const nsResult = await updateApiKeyNotificationSettings(editKey.id, {
        discordWebhookUrl: nsDiscordWebhookUrl.trim(),
        notifyEmail: nsNotifyEmail.trim(),
        notifyOnExecuteJs: nsNotifyOnExecuteJs,
        notifyOnMacroExecute: nsNotifyOnMacroExecute,
        notifyOnRateLimit: nsNotifyOnRateLimit,
        notifyOnError: nsNotifyOnError,
      });
      if (!nsResult.ok) {
        saving = false;
        message = `The key is saved, but the notification settings are not: ${nsResult.error}`;
        messageType = 'error';
        return;
      }
    }

    saving = false;

    if (result.ok) {
      const createdKey = !isEdit && 'key' in result.data ? (result.data as any).key : undefined;
      onSave(createdKey);
    } else {
      message = result.error;
      messageType = 'error';
    }
  }
</script>

<div class="key-form card">
  <h3 class="card-title mb-2">{isEdit ? 'Edit Scoped Key' : 'Create Scoped Key'}</h3>

  <form onsubmit={handleSubmit}>
    <div class="form-group">
      <label class="form-label" for="sk-name">Name *</label>
      <input class="form-input" type="text" id="sk-name" bind:value={name} placeholder="e.g. Discord Bot" required />
    </div>

    <div class="form-row">
      <div class="form-group">
        <label class="form-label" for="sk-limit">Monthly Limit</label>
        <input class="form-input" type="number" id="sk-limit" bind:value={monthlyLimit} bind:this={limitInput} placeholder="No limit" min="0" step="1" />
        <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">{LIMIT_HINT}</p>
      </div>
      <div class="form-group">
        <label class="form-label" for="sk-expires">Expires At</label>
        <input class="form-input" type="datetime-local" id="sk-expires" bind:value={expiresAt} bind:this={expiresInput} />
      </div>
    </div>

    <div class="form-row">
      <div class="form-group">
        <label class="form-label" for="sk-endpoint-allow">Endpoint Allowlist</label>
        <input class="form-input" type="text" id="sk-endpoint-allow" bind:value={endpointAllowlist} placeholder="e.g. /get, /roll, /tables/*" />
        <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">
          Paths this key can call, separated by commas. Use an exact path, or a prefix that ends with *. Leave it empty to allow every path.
        </p>
      </div>
      <div class="form-group">
        <label class="form-label" for="sk-endpoint-deny">Endpoint Denylist</label>
        <input class="form-input" type="text" id="sk-endpoint-deny" bind:value={endpointDenylist} placeholder="e.g. /execute-js, /upload" />
        <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">
          Paths this key can never call. A denied path always wins over an allowed path.
        </p>
      </div>
    </div>

    <hr class="divider" />

    <button type="button" class="collapsible-trigger" class:open={scopesOpen} onclick={() => scopesOpen = !scopesOpen}>
      <span class="arrow">&#9654;</span>
      Scopes *
    </button>

    {#if scopesOpen}
      <div class="mt-1 mb-2">
        <div class="scope-header">
          <p class="text-muted" style="font-size: 0.8rem; margin: 0;">
            Select the scopes this key holds. The form marks a dangerous scope in red.
          </p>
          <div class="scope-controls">
            <button type="button" class="btn btn-sm btn-ghost" onclick={selectAll}>Select All</button>
            <button type="button" class="btn btn-sm btn-ghost" onclick={resetDefaults}>Reset to Defaults</button>
            <button type="button" class="btn btn-sm btn-ghost" onclick={clearAll}>Clear All</button>
          </div>
        </div>
        {#each visibleScopeGroups as [group, scopes]}
          <div class="scope-group">
            <span class="scope-group-label">{group}</span>
            <div class="scope-items">
              {#each scopes as scope}
                <label class="scope-checkbox" class:dangerous={scope in dangerDetails}>
                  <input type="checkbox" checked={selectedScopes.has(scope)} onchange={() => toggleScope(scope)} />
                  <span>{scope}</span>
                  {#if scope in dangerDetails}
                    <span class="badge badge-expired" style="margin-left: 0.25rem; font-size: 0.65rem;">dangerous</span>
                  {/if}
                </label>
              {/each}
            </div>
          </div>
        {/each}

        {#if knownClients.length > 0}
          <div class="mt-2">
            <span class="scope-group-label">Allowed Worlds</span>
            <p class="text-muted mb-1" style="font-size: 0.8rem;">
              Limit this key to specific worlds. If you check none, the key can reach every world.
            </p>
            {#each knownClients as client (client.id)}
              <label class="scope-checkbox" style="display: flex; margin-bottom: 0.25rem;">
                <input type="checkbox" checked={selectedClientIds.has(client.clientId)} onchange={() => toggleKnownClient(client.clientId)} />
                <span>
                  {client.customName || client.worldTitle || client.clientId.substring(0, 16)}
                  {#if client.isOnline}
                    <span class="badge badge-active" style="margin-left: 0.25rem;">online</span>
                  {/if}
                </span>
              </label>
            {/each}
          </div>

          {#if selectedClientIds.size > 0}
            <div class="mt-2">
              <span class="scope-group-label">Player Restriction</span>
              <p class="text-muted mb-1" style="font-size: 0.8rem;">
                Limit the key to one player in each world you selected. If you select a player for one world, select a player for each world.
              </p>
              {#each Array.from(selectedClientIds) as clientId (clientId)}
                {@const client = knownClients.find(c => c.clientId === clientId)}
                {@const users = knownUsersByClientId[clientId] ?? []}
                <div class="client-user-row">
                  <span class="client-user-label">
                    {client?.customName || client?.worldTitle || clientId.substring(0, 16)}
                  </span>
                  <select class="form-select" style="font-size: 0.8rem;"
                    bind:value={selectedUserIds[clientId]}>
                    <option value="">Unrestricted (any user)</option>
                    {#each users as u (u.userId)}
                      <option value={u.userId}>{u.name} ({roleNames[u.role] ?? `role ${u.role}`})</option>
                    {/each}
                    {#if users.length === 0}
                      <option disabled value="">No stored users. Connect the world first.</option>
                    {/if}
                  </select>
                </div>
              {/each}
              {#if partialBinding}
                <p class="form-error" style="font-size: 0.8rem;">
                  Select a player for each world, or for no world.
                </p>
              {/if}
            </div>
          {/if}
        {/if}
      </div>
    {/if}

    {#if isEdit}
      <hr class="divider" />

      <button type="button" class="collapsible-trigger" class:open={notificationsOpen} onclick={() => notificationsOpen = !notificationsOpen}>
        <span class="arrow">&#9654;</span>
        Per-key Notifications
        {#if nsLoadError}
          <span class="badge badge-expired" style="margin-left: 0.5rem;">not loaded</span>
        {/if}
      </button>

      {#if notificationsOpen}
        <div class="mt-1">
          <p class="text-muted mb-1" style="font-size: 0.8rem;">
            These notifications fire for events on this key only. They run beside your account-wide notifications, not instead of them.
          </p>

          {#if nsLoaded}
            <div class="form-group">
              <label class="form-label" for="sk-ns-discord">Discord Webhook URL</label>
              <input class="form-input" type="url" id="sk-ns-discord" bind:value={nsDiscordWebhookUrl} placeholder="https://discord.com/api/webhooks/..." />
            </div>

            {#if nsSmtpAvailable}
              <div class="form-group">
                <label class="form-label" for="sk-ns-email">Notification Email</label>
                <input class="form-input" type="email" id="sk-ns-email" bind:value={nsNotifyEmail} placeholder="you@example.com" />
              </div>
            {/if}

            <div class="form-group">
              <span class="scope-group-label">Notify me when&hellip;</span>
              <div class="ns-checkbox-list">
                <label class="scope-checkbox">
                  <input type="checkbox" bind:checked={nsNotifyOnExecuteJs} />
                  <span>An application makes an execute-js call</span>
                </label>
                <label class="scope-checkbox">
                  <input type="checkbox" bind:checked={nsNotifyOnMacroExecute} />
                  <span>An application makes a macro-execute call</span>
                </label>
                <label class="scope-checkbox">
                  <input type="checkbox" bind:checked={nsNotifyOnRateLimit} />
                  <span>A request hits a rate limit</span>
                </label>
                <label class="scope-checkbox">
                  <input type="checkbox" bind:checked={nsNotifyOnError} />
                  <span>An error occurs</span>
                </label>
              </div>
            </div>

            <div class="flex gap-1 mt-1">
              <button class="btn btn-secondary" type="button" onclick={handleTestNotification} disabled={nsTesting}>
                {nsTesting ? 'Sending…' : 'Test Notification'}
              </button>
            </div>

            {#if nsMessage}
              <div class="alert mt-1" class:alert-success={nsMessageType === 'success'} class:alert-error={nsMessageType === 'error'}>
                {nsMessage}
              </div>
            {/if}
          {:else if nsLoadError}
            <!-- The fields hold default values until the stored settings load. Thus they stay hidden: a save of typed values would be dropped. -->
            <div class="alert alert-error">
              The notification settings of this key did not load ({nsLoadError}). A save of this form does not change them.
            </div>
            <button class="btn btn-secondary mt-1" type="button" onclick={loadNotificationSettings} disabled={nsLoading}>
              Try again
            </button>
          {:else}
            <p class="text-muted" style="font-size: 0.875rem;">Loading the notification settings…</p>
          {/if}
        </div>
      {/if}
    {/if}

    <div class="flex gap-1 mt-2">
      <button class="btn btn-primary" type="submit" disabled={saving}>
        {saving ? 'Saving…' : (isEdit ? 'Update Key' : 'Create Key')}
      </button>
      <button class="btn btn-secondary" type="button" onclick={onCancel}>Cancel</button>
    </div>

    {#if message}
      <div class="alert mt-1" class:alert-error={messageType === 'error'}>
        {message}
      </div>
    {/if}
  </form>
</div>

<style>
  .scope-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 0.75rem;
  }

  .scope-controls {
    display: flex;
    gap: 0.375rem;
    flex-shrink: 0;
  }

  .scope-group {
    margin-bottom: 0.75rem;
  }

  .scope-group-label {
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--color-text-muted);
    display: block;
    margin-bottom: 0.25rem;
  }

  .scope-items {
    display: flex;
    flex-wrap: wrap;
    gap: 0.375rem 1rem;
  }

  .scope-checkbox {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    font-size: 0.85rem;
    cursor: pointer;
  }

  .scope-checkbox input[type="checkbox"] {
    width: 0.9rem;
    height: 0.9rem;
    accent-color: var(--color-primary);
  }

  .scope-checkbox.dangerous {
    color: var(--color-error);
  }

  .client-user-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.375rem;
  }

  .client-user-label {
    font-size: 0.8rem;
    color: var(--color-text-muted);
    min-width: 8rem;
    flex-shrink: 0;
  }

  .ns-checkbox-list {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    margin-top: 0.25rem;
  }
</style>
