<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchKeyRequest, approveKeyRequest, denyKeyRequest, fetchKnownClients } from '../../lib/api';
  import type { KeyRequestDetails, KnownClient } from '../../lib/types';
  import ConfirmModal from '../ui/ConfirmModal.svelte';
  import { headlessEnabled } from '../../lib/config';
  import { scopeDescriptions, dangerDetails, scopeGroups, scopeGroupsToShow } from '../../lib/scopeDescriptions';
  import { toLocalInputValue, inputToISO, readLimit, LIMIT_HINT } from '../../lib/time';

  interface Props {
    code: string;
  }

  let { code }: Props = $props();

  let request = $state<KeyRequestDetails | null>(null);
  let knownClients = $state<KnownClient[]>([]);
  let loading = $state(true);
  let processing = $state(false);
  let message = $state('');
  let messageType = $state<'success' | 'error'>('error');
  let approvedKeyValue = $state<string | null>(null);

  // Form state
  let selectedScopes = $state<Set<string>>(new Set());
  let selectedClientIds = $state<Set<string>>(new Set());
  // "All worlds" is an explicit choice. It starts on when the application
  // names no world, and it is not available when the application names worlds.
  let allWorlds = $state(true);
  let monthlyLimit = $state('');
  let expiresAt = $state('');
  let limitInput = $state<HTMLInputElement | null>(null);
  let expiresInput = $state<HTMLInputElement | null>(null);

  onMount(async () => {
    const [reqResult, clientsResult] = await Promise.all([
      fetchKeyRequest(code),
      fetchKnownClients(),
    ]);

    loading = false;

    if (reqResult.ok) {
      request = reqResult.data;
      selectedScopes = new Set(request.requestedScopes || []);
      selectedClientIds = new Set(request.requestedClientIds || []);
      allWorlds = !(request.requestedClientIds?.length);
      monthlyLimit = request.suggestedMonthlyLimit ? request.suggestedMonthlyLimit.toString() : '';
      expiresAt = toLocalInputValue(request.suggestedExpiry);
    } else {
      message = reqResult.error;
      messageType = 'error';
    }

    if (clientsResult.ok) {
      knownClients = clientsResult.data.clients || [];
      // A requested ID that is not a world of this account has no checkbox,
      // thus it must not stay in the selection.
      const known = new Set(knownClients.map(c => c.clientId));
      selectedClientIds = new Set([...selectedClientIds].filter(id => known.has(id)));
    } else if (request) {
      selectedClientIds = new Set();
      message = 'The list of your worlds did not load. Load the page again.';
      messageType = 'error';
    }
  });

  function toggleScope(scope: string) {
    // Unchecking always works. Checking works only for a requested scope.
    if (selectedScopes.has(scope)) {
      selectedScopes.delete(scope);
      selectedScopes = new Set(selectedScopes);
    } else if (request?.requestedScopes.includes(scope)) {
      selectedScopes.add(scope);
      selectedScopes = new Set(selectedScopes);
    }
  }

  function toggleClient(clientId: string) {
    if (selectedClientIds.has(clientId)) {
      selectedClientIds.delete(clientId);
    } else if (!request?.requestedClientIds?.length || request.requestedClientIds.includes(clientId)) {
      selectedClientIds.add(clientId);
    }
    selectedClientIds = new Set(selectedClientIds);
  }

  let asksForWorlds = $derived((request?.requestedClientIds?.length ?? 0) > 0);

  let grantsAllWorlds = $derived(!asksForWorlds && allWorlds);

  // The relay reads an empty scope list as "every requested scope" and an
  // empty world list as "every world of the account". Thus an empty list goes
  // to the relay only when "All worlds" is on.
  let blockReason = $derived(
    selectedScopes.size === 0
      ? 'Select at least one scope. To grant nothing, deny the request.'
      : grantsAllWorlds || selectedClientIds.size > 0
        ? ''
        : asksForWorlds
          ? 'Select at least one world. The application asked for specific worlds. To grant no world, deny the request.'
          : 'Select at least one world, or select "All worlds". To grant no world, deny the request.'
  );

  async function handleApprove() {
    message = '';
    messageType = 'error';
    if (blockReason) {
      message = blockReason;
      return;
    }
    const limit = readLimit(monthlyLimit, 'Monthly Request Limit', limitInput);
    if (!limit.ok) {
      message = limit.error;
      return;
    }
    // The browser gives an empty value for a date that is not complete.
    if (expiresInput?.validity?.badInput) {
      message = 'Expiry Date is not complete. Enter the date and the time, or clear the field for no expiry.';
      return;
    }

    processing = true;

    const result = await approveKeyRequest(code, {
      scopes: Array.from(selectedScopes),
      clientIds: grantsAllWorlds ? [] : Array.from(selectedClientIds),
      monthlyLimit: limit.value,
      expiresAt: inputToISO(expiresAt, request?.suggestedExpiry) ?? '',
    });

    processing = false;

    if (result.ok) {
      message = 'Key request approved. This tab closes in a moment.';
      messageType = 'success';
      if (result.data.key) {
        approvedKeyValue = result.data.key;
      }
      setTimeout(() => window.close(), 3000);
    } else {
      message = result.error;
      messageType = 'error';
    }
  }

  let denyModalOpen = $state(false);

  function handleDenyClick() { denyModalOpen = true; }

  async function handleDeny() {
    denyModalOpen = false;
    processing = true;
    message = '';

    const result = await denyKeyRequest(code);

    processing = false;

    if (result.ok) {
      message = 'Key request denied. This tab closes in a moment.';
      messageType = 'success';
      setTimeout(() => window.close(), 3000);
    } else {
      message = result.error;
      messageType = 'error';
    }
  }

  let visibleScopeGroups = $derived(scopeGroupsToShow($headlessEnabled, request?.requestedScopes || []));

  // An ungrouped scope is still granted, so it must not be invisible here.
  let ungroupedScopes = $derived(
    (request?.requestedScopes || []).filter(s => !Object.values(scopeGroups).some(g => g.includes(s)))
  );

  let displayScopeGroups = $derived(
    ungroupedScopes.length > 0
      ? [...visibleScopeGroups, ['Other', ungroupedScopes] as [string, string[]]]
      : visibleScopeGroups
  );
</script>

<ConfirmModal
  open={denyModalOpen}
  title="Deny key request"
  message="Deny this key request? The application receives no key."
  confirmLabel="Deny"
  dangerous={true}
  onConfirm={handleDeny}
  onCancel={() => denyModalOpen = false}
/>

<h2 class="page-title">Approve Key Request</h2>

{#if loading}
  <div class="card">
    <p class="text-muted">Loading request details…</p>
  </div>
{:else if !request}
  <div class="card">
    <div class="alert alert-error">
      {message || 'This key request does not exist, or it expired.'}
    </div>
  </div>
{:else if request.status !== 'pending'}
  <div class="card">
    <div class="alert alert-warning">
      This key request is already {request.status}.
    </div>
  </div>
{:else}
  <div class="card">
    <h3 class="card-title mb-1">Application Details</h3>
    <div class="info-grid">
      <div class="info-row">
        <span class="form-label">App Name</span>
        <span>{request.appName}</span>
      </div>
      {#if request.appDescription}
        <div class="info-row">
          <span class="form-label">Description</span>
          <span>{request.appDescription}</span>
        </div>
      {/if}
      {#if request.appUrl}
        <div class="info-row">
          <span class="form-label">URL</span>
          <a href={request.appUrl} target="_blank" rel="noopener">{request.appUrl}</a>
        </div>
      {/if}
      <div class="info-row">
        <span class="form-label">Expires</span>
        <span>{new Date(request.expiresAt).toLocaleString()}</span>
      </div>
    </div>
  </div>

  <div class="card">
    <h3 class="card-title mb-1">Requested Scopes</h3>
    <p class="text-muted mb-2" style="font-size: 0.8rem;">
      Uncheck any scope you do not want to grant. You cannot add a scope that the application did not request.
    </p>

    {#each displayScopeGroups as [group, scopes]}
      {@const relevantScopes = scopes.filter(s => request?.requestedScopes.includes(s))}
      {#if relevantScopes.length > 0}
        <div class="scope-group">
          <span class="scope-group-label">{group}</span>
          <div class="scope-items">
            {#each relevantScopes as scope}
              {@const isDangerous = scope in dangerDetails}
              <label class="checkbox-label" class:dangerous={isDangerous}>
                <input type="checkbox" checked={selectedScopes.has(scope)} onchange={() => toggleScope(scope)} />
                <span>
                  {scope}
                  {#if isDangerous}
                    <span class="badge badge-expired" style="margin-left: 0.25rem;">dangerous</span>
                  {/if}
                </span>
              </label>
              {#if scopeDescriptions[scope]}
                <p class="scope-desc">{scopeDescriptions[scope]}</p>
              {/if}
              {#if isDangerous}
                <div class="danger-box">
                  <i class="fa-solid fa-triangle-exclamation"></i>
                  {dangerDetails[scope]}
                </div>
              {/if}
            {/each}
          </div>
        </div>
      {/if}
    {/each}
  </div>

  <div class="card">
    <h3 class="card-title mb-1">Allowed Worlds</h3>
    <p class="text-muted mb-2" style="font-size: 0.8rem;">
      {#if request?.requestedClientIds?.length}
        Uncheck any world you do not want to grant. You cannot add a world that the application did not request.
      {:else}
        The application did not ask for specific worlds. Keep "All worlds", or clear it and select the worlds this key can reach.
      {/if}
    </p>

    {#if !asksForWorlds}
      <label class="checkbox-label mb-1">
        <input type="checkbox" bind:checked={allWorlds} />
        <span>All worlds of your account, also a world that you pair later</span>
      </label>
    {/if}

    {#if grantsAllWorlds}
      <!-- No list: the key is not limited to a world. -->
    {:else if knownClients.length === 0}
      <p class="text-muted" style="font-size: 0.875rem;">No paired worlds yet.</p>
    {:else}
      {@const visibleClients = (request?.requestedClientIds?.length)
        ? knownClients.filter(c => request!.requestedClientIds.includes(c.clientId))
        : knownClients}
      {#if visibleClients.length === 0}
        <p class="text-muted" style="font-size: 0.875rem;">No world matches this request.</p>
      {:else}
        {#each visibleClients as client (client.id)}
          <label class="checkbox-label mb-1">
            <input type="checkbox" checked={selectedClientIds.has(client.clientId)} onchange={() => toggleClient(client.clientId)} />
            <span>
              {client.customName || client.worldTitle || client.clientId}
              {#if client.isOnline}
                <span class="badge badge-active" style="margin-left: 0.25rem;">online</span>
              {/if}
            </span>
          </label>
        {/each}
      {/if}
    {/if}

    {#if !grantsAllWorlds && selectedClientIds.size === 0}
      {#if asksForWorlds}
        <p class="warn-inline">No world is selected. Select at least one world, or deny the request.</p>
      {:else}
        <p class="warn-inline">No world is selected. Select at least one world, or select "All worlds".</p>
      {/if}
    {/if}
  </div>

  <div class="card">
    <h3 class="card-title mb-1">Limits</h3>
    <div class="form-row">
      <div class="form-group">
        <label class="form-label" for="kr-limit">Monthly Request Limit</label>
        <input class="form-input" type="number" id="kr-limit" bind:value={monthlyLimit} bind:this={limitInput} placeholder="No limit" min="0" step="1" />
        <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">{LIMIT_HINT}</p>
      </div>
      <div class="form-group">
        <label class="form-label" for="kr-expires">Expiry Date</label>
        <input class="form-input" type="datetime-local" id="kr-expires" bind:value={expiresAt} bind:this={expiresInput} />
        <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">Your local time. Leave it empty for no expiry.</p>
      </div>
    </div>
  </div>

  <div class="card">
    {#if approvedKeyValue}
      <div class="alert alert-success mb-2" style="border: 2px solid var(--color-success);">
        <strong>Key approved and created.</strong>
        {#if request.callbackUrl}
          <p style="font-size: 0.85rem; margin-top: 0.25rem;">The relay sent the key to the callback URL of the application.</p>
        {/if}
      </div>
    {:else}
      {#if blockReason}
        <p class="warn-inline" style="margin: 0 0 0.75rem;">{blockReason}</p>
      {:else}
        <p class="text-muted" style="font-size: 0.875rem; margin: 0 0 0.75rem;">
          Approval grants {selectedScopes.size} scope{selectedScopes.size !== 1 ? 's' : ''} on
          {grantsAllWorlds
            ? 'every world of your account'
            : `${selectedClientIds.size} world${selectedClientIds.size !== 1 ? 's' : ''}`}.
        </p>
      {/if}
      <div class="flex gap-1">
        <button class="btn btn-primary" onclick={handleApprove} disabled={processing || !!blockReason}>
          {processing ? 'Processing…' : 'Approve'}
        </button>
        <button class="btn btn-danger" onclick={handleDenyClick} disabled={processing}>
          Deny
        </button>
      </div>
    {/if}

    {#if message}
      <div class="alert mt-1" class:alert-success={messageType === 'success'} class:alert-error={messageType === 'error'}>
        {message}
      </div>
    {/if}
  </div>
{/if}

<style>
  .info-grid {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .info-row {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
  }

  .info-row a {
    color: var(--color-primary);
    text-decoration: underline;
    text-underline-offset: 2px;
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
    flex-direction: column;
    gap: 0.25rem;
  }

  .checkbox-label {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    cursor: pointer;
  }

  .checkbox-label input[type="checkbox"] {
    width: 1rem;
    height: 1rem;
    accent-color: var(--color-primary);
  }

  .checkbox-label.dangerous {
    color: var(--color-error);
  }

  .scope-desc {
    font-size: 0.78rem;
    color: var(--color-text-muted);
    margin: 0 0 0.25rem 1.5rem;
  }

  .danger-box {
    font-size: 0.78rem;
    color: var(--color-error);
    background: color-mix(in srgb, var(--color-error) 10%, transparent);
    border: 1px solid color-mix(in srgb, var(--color-error) 30%, transparent);
    border-radius: 4px;
    padding: 0.4rem 0.6rem;
    margin: 0 0 0.5rem 1.5rem;
    display: flex;
    gap: 0.4rem;
    align-items: flex-start;
  }

  .mb-1 {
    margin-bottom: 0.5rem;
  }

  .warn-inline {
    font-size: 0.8rem;
    color: var(--color-warning, #b45309);
    margin: 0.5rem 0 0;
  }
</style>
