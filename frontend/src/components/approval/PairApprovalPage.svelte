<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchPairRequest, approvePairRequest, denyPairRequest } from '../../lib/api';
  import type { PairRequestDetails, KnownClient } from '../../lib/types';
  import ConfirmModal from '../ui/ConfirmModal.svelte';
  import { scopeDescriptions, dangerDetails } from '../../lib/scopeDescriptions';
  import { readLimit, LIMIT_HINT } from '../../lib/time';

  interface Props {
    code: string;
  }

  let { code }: Props = $props();

  let request = $state<PairRequestDetails | null>(null);
  let loading = $state(true);
  let processing = $state(false);
  let message = $state('');
  let messageType = $state<'success' | 'error'>('error');
  let done = $state(false);
  let upgraded = $state(false);

  let selectedScopes = $state<string[]>([]);
  let selectedTargets = $state<string[]>([]);
  let rateLimit = $state<number | null>(0);
  let rateInput = $state<HTMLInputElement | null>(null);
  let showCrossWorld = $state(false);


  onMount(async () => {
    const result = await fetchPairRequest(code);
    loading = false;
    if (result.ok) {
      request = result.data;
      // Union requested + already-approved so existing selections are preserved.
      const requestedScopes = request.requestedRemoteScopes || [];
      const currentScopes = request.currentRemoteScopes || [];
      selectedScopes = [...new Set([...currentScopes, ...requestedScopes])];
      const requestedTargets = request.requestedTargetClients || [];
      const currentTargets = request.currentAllowedTargetClients || [];
      selectedTargets = [...new Set([...currentTargets, ...requestedTargets])];
      // "*" (all worlds) supersedes specific targets, thus do not persist a mixed list.
      if (selectedTargets.includes('*')) selectedTargets = ['*'];
      rateLimit = request.currentRemoteRequestsPerHour ?? 0;
      showCrossWorld = selectedScopes.length > 0 || selectedTargets.length > 0;
    } else {
      message = result.error;
      messageType = 'error';
    }
  });

  function toggleScope(scope: string) {
    if (selectedScopes.includes(scope)) {
      selectedScopes = selectedScopes.filter(s => s !== scope);
    } else {
      selectedScopes = [...selectedScopes, scope];
    }
  }

  function toggleTarget(clientId: string) {
    if (selectedTargets.includes(clientId)) {
      selectedTargets = selectedTargets.filter(t => t !== clientId);
    } else {
      selectedTargets = [...selectedTargets, clientId];
    }
  }

  function toggleWildcardTarget() {
    if (selectedTargets.includes('*')) {
      selectedTargets = selectedTargets.filter(t => t !== '*');
    } else {
      selectedTargets = ['*'];
    }
  }

  let hasWildcard      = $derived(selectedTargets.includes('*'));
  let missingTargets   = $derived(selectedScopes.length > 0 && selectedTargets.length === 0);
  let missingScopes    = $derived(selectedTargets.length > 0 && selectedScopes.length === 0);
  let displayClients   = $derived(
    request
      ? (request.knownClients || []).filter(c => c.clientId !== request.clientId)
      : []
  );
  // Every scope that approval stores (current ∪ requested) needs a checkbox, so
  // an already-granted scope is never selected but invisible.
  let displayScopes  = $derived([
    ...new Set([...(request?.currentRemoteScopes || []), ...(request?.requestedRemoteScopes || [])]),
  ]);
  // Carried over from an earlier grant, thus flagged in the UI.
  let preApprovedScopes = $derived(new Set(
    (request?.currentRemoteScopes || []).filter(s => !(request?.requestedRemoteScopes || []).includes(s))
  ));

  function clientLabel(client: KnownClient): string {
    return client.customName || client.worldTitle || client.clientId;
  }

  async function handleApprove() {
    message = '';
    // The relay reads the limit as a whole number and answers 400, with no
    // field name, for a different value.
    const limit = readLimit(rateLimit, 'Rate limit', rateInput);
    if (!limit.ok) {
      message = limit.error;
      messageType = 'error';
      showCrossWorld = true;
      return;
    }
    processing = true;
    const result = await approvePairRequest(code, {
      remoteScopes: selectedScopes,
      allowedTargetClients: selectedTargets,
      remoteRequestsPerHour: limit.value ?? 0,
    });
    processing = false;
    if (result.ok) {
      done = true;
      upgraded = !!result.data.upgraded;
      message = upgraded
        ? 'Cross-world permissions updated. This tab closes in a moment.'
        : 'Pairing approved. Your Foundry module connects in a moment. This tab closes after that.';
      messageType = 'success';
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
    const result = await denyPairRequest(code);
    processing = false;
    if (result.ok) {
      done = true;
      message = 'Pairing request denied.';
      messageType = 'success';
    } else {
      message = result.error;
      messageType = 'error';
    }
  }
</script>

<ConfirmModal
  open={denyModalOpen}
  title="Deny pairing request"
  message="Deny this pairing request? The Foundry module receives no connection token."
  confirmLabel="Deny"
  dangerous={true}
  onConfirm={handleDeny}
  onCancel={() => denyModalOpen = false}
/>

<h2 class="page-title">
  {#if request?.upgradeOnly}
    Upgrade World Permissions
  {:else}
    Pair Foundry World
  {/if}
</h2>

{#if loading}
  <div class="card">
    <p class="text-muted">Loading request details…</p>
  </div>
{:else if !request}
  <div class="card">
    <div class="alert alert-error">
      {message || 'This pair request does not exist, or it expired.'}
    </div>
  </div>
{:else if request.status !== 'pending'}
  <div class="card">
    <div class="alert alert-warning">
      This pair request is already {request.status}.
    </div>
  </div>
{:else}
  <div class="card">
    <h3 class="card-title mb-1">World Details</h3>
    {#if request.upgradeOnly}
      <div class="alert alert-info mb-2" style="font-size: 0.85rem;">
        This world is already paired. Approval updates the cross-world permissions only. It creates no new connection token.
      </div>
    {/if}
    <div class="info-grid">
      <div class="info-row">
        <span class="form-label">World</span>
        <span>{request.worldTitle || request.worldId}</span>
      </div>
      {#if request.systemTitle}
        <div class="info-row">
          <span class="form-label">System</span>
          <span>{request.systemTitle}{request.systemVersion ? ` v${request.systemVersion}` : ''}</span>
        </div>
      {/if}
      {#if request.foundryVersion}
        <div class="info-row">
          <span class="form-label">Foundry</span>
          <span>v{request.foundryVersion}</span>
        </div>
      {/if}
      <div class="info-row">
        <span class="form-label">Expires</span>
        <span>{new Date(request.expiresAt).toLocaleString()}</span>
      </div>
    </div>
  </div>

  <div class="card">
    <div class="cross-world-header" role="button" tabindex="0"
      onclick={() => showCrossWorld = !showCrossWorld}
      onkeydown={(e) => e.key === 'Enter' && (showCrossWorld = !showCrossWorld)}>
      <h3 class="card-title" style="margin: 0;">
        Cross-World Permissions
        {#if selectedScopes.length > 0 || selectedTargets.length > 0}
          <span class="badge badge-active" style="margin-left: 0.5rem; font-size: 0.7rem; vertical-align: middle;">
            {selectedScopes.length} scope{selectedScopes.length !== 1 ? 's' : ''},
            {hasWildcard ? 'all worlds' : `${selectedTargets.length} target${selectedTargets.length !== 1 ? 's' : ''}`}
          </span>
        {:else}
          <span class="badge" style="margin-left: 0.5rem; font-size: 0.7rem; vertical-align: middle; background: var(--color-border); color: var(--color-text-muted);">
            none
          </span>
        {/if}
      </h3>
      <span class="chevron" class:open={showCrossWorld}>▾</span>
    </div>

    {#if showCrossWorld}
      <div class="cross-world-body">
        <p class="text-muted" style="font-size: 0.8rem; margin-bottom: 1rem;">
          Let this world send requests through the relay to your other worlds.
          Both sections are optional. Leave them empty and this world gets no cross-world access.
        </p>

        <div class="section-label">Allowed target worlds</div>
        <p class="text-muted" style="font-size: 0.8rem; margin-bottom: 0.5rem;">
          Which of your other worlds can this world send remote requests to?
        </p>

        <label class="checkbox-label" style="font-weight: 600; margin-bottom: 0.4rem;">
          <input type="checkbox" checked={hasWildcard} onchange={toggleWildcardTarget} />
          Allow all worlds
        </label>

        {#if displayClients.length === 0}
          <p class="text-muted" style="font-size: 0.875rem;">You have no other paired worlds.</p>
        {:else}
          <div class="checkbox-list" class:disabled-list={hasWildcard}>
            {#each displayClients as client (client.id)}
              <label class="checkbox-label" class:muted={hasWildcard}>
                <input type="checkbox"
                  checked={selectedTargets.includes(client.clientId)}
                  disabled={hasWildcard}
                  onchange={() => toggleTarget(client.clientId)} />
                <span>
                  {clientLabel(client)}
                  {#if client.isOnline}
                    <span class="badge badge-active" style="margin-left: 0.25rem; font-size: 0.7rem;">online</span>
                  {/if}
                </span>
              </label>
            {/each}
          </div>
        {/if}

        {#if missingTargets}
          <p class="warn-inline">⚠ You selected scopes but no target worlds. This world cannot make cross-world requests.</p>
        {:else if missingScopes}
          <p class="warn-inline">⚠ You selected target worlds but no scopes. This world cannot act on them.</p>
        {/if}

        <div class="section-label" style="margin-top: 1rem;">Allowed scopes</div>
        <p class="text-muted" style="font-size: 0.8rem; margin-bottom: 0.5rem;">
          Operations that this world can run on its allowed target worlds.
        </p>
        {#if displayScopes.length === 0}
          <p class="text-muted" style="font-size: 0.875rem;">The world requested no scopes.</p>
        {:else}
          <div class="scope-list">
            {#each displayScopes as scope}
              {@const isDangerous = scope in dangerDetails}
              <label class="scope-label" class:dangerous={isDangerous}>
                <input type="checkbox"
                  checked={selectedScopes.includes(scope)}
                  onchange={() => toggleScope(scope)} />
                <span>
                  {scope}
                  {#if isDangerous}
                    <span class="badge badge-expired" style="margin-left: 0.25rem; font-size: 0.65rem;">dangerous</span>
                  {/if}
                  {#if preApprovedScopes.has(scope)}
                    <span class="badge badge-active" style="margin-left: 0.25rem; font-size: 0.65rem;">already granted</span>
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
        {/if}

        <div class="form-group" style="margin-top: 1rem; max-width: 260px;">
          <label class="form-label" for="pr-rate-limit">
            Rate limit (remote requests / hour)
          </label>
          <input class="form-input" type="number" id="pr-rate-limit"
            bind:value={rateLimit} bind:this={rateInput} min="0" step="1" placeholder="No limit" />
          <p class="text-muted" style="font-size: 0.75rem; margin: 0.25rem 0 0;">{LIMIT_HINT}</p>
        </div>
      </div>
    {/if}
  </div>

  <div class="card">
    {#if done}
      <div class="alert alert-success">
        {message}
      </div>
    {:else}
      {#if !request.upgradeOnly}
        <p class="text-muted" style="font-size: 0.875rem; margin-bottom: 0.75rem;">
          Approval links <strong>{request.worldTitle || request.worldId}</strong> to your account, and the relay
          can then forward REST API requests to that world. Change or revoke the access at any time on the
          <strong>Connections</strong> page.
        </p>
      {/if}
      <p class="text-muted" style="font-size: 0.875rem; margin-bottom: 0.75rem;">
        {#if selectedScopes.length === 0 || selectedTargets.length === 0}
          Cross-world access after approval: none.
        {:else}
          Cross-world access after approval: {selectedScopes.length} scope{selectedScopes.length !== 1 ? 's' : ''} on
          {hasWildcard ? 'all your other worlds' : `${selectedTargets.length} world${selectedTargets.length !== 1 ? 's' : ''}`}.
        {/if}
      </p>
      <div class="flex gap-1">
        <button class="btn btn-primary" onclick={handleApprove} disabled={processing}>
          {#if processing}
            Processing…
          {:else if request.upgradeOnly}
            Upgrade Permissions
          {:else}
            Approve Pairing
          {/if}
        </button>
        <button class="btn btn-danger" onclick={handleDenyClick} disabled={processing}>
          Deny
        </button>
      </div>
    {/if}

    {#if message && !done}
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

  .mb-1 { margin-bottom: 0.5rem; }
  .mb-2 { margin-bottom: 0.75rem; }

  .cross-world-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    cursor: pointer;
    user-select: none;
  }

  .chevron {
    font-size: 1.1rem;
    color: var(--color-text-muted);
    transition: transform 0.15s ease;
  }

  .chevron.open {
    transform: rotate(180deg);
  }

  .cross-world-body {
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid var(--color-border);
  }

  .section-label {
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--color-text-muted);
    margin-bottom: 0.25rem;
  }

  .checkbox-list {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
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

  .scope-list {
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
  }

  .scope-label {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.8rem;
    cursor: pointer;
  }

  .scope-label input[type="checkbox"] {
    width: 0.9rem;
    height: 0.9rem;
    accent-color: var(--color-primary);
  }

  .scope-label.dangerous {
    color: var(--color-error);
  }

  .scope-desc {
    font-size: 0.75rem;
    color: var(--color-text-muted);
    margin: 0 0 0.2rem 1.4rem;
  }

  .danger-box {
    font-size: 0.75rem;
    color: var(--color-error);
    background: color-mix(in srgb, var(--color-error) 10%, transparent);
    border: 1px solid color-mix(in srgb, var(--color-error) 30%, transparent);
    border-radius: 4px;
    padding: 0.35rem 0.5rem;
    margin: 0 0 0.4rem 1.4rem;
    display: flex;
    gap: 0.4rem;
    align-items: flex-start;
  }

  .alert-info {
    background: rgba(59, 130, 246, 0.08);
    border: 1px solid rgba(59, 130, 246, 0.3);
    border-radius: 4px;
    padding: 0.5rem 0.75rem;
    color: var(--color-text);
  }

  .warn-inline {
    font-size: 0.8rem;
    color: var(--color-warning, #f59e0b);
    margin-top: 0.4rem;
  }

  .disabled-list { opacity: 0.4; pointer-events: none; }
  .muted { color: var(--color-text-muted); }
</style>
