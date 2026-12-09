<script lang="ts">
  import { user, clearUser } from '../../lib/auth';
  import { regenerateKey } from '../../lib/api';
  import ConfirmModal from '../ui/ConfirmModal.svelte';

  let regenLoading = $state(false);
  let modalOpen = $state(false);
  let password = $state('');
  let modalError = $state('');

  function openReset() {
    password = '';
    modalError = '';
    modalOpen = true;
  }

  async function handleReset() {
    const email = $user?.email;
    if (!email || !password) return;

    regenLoading = true;
    const result = await regenerateKey(email, password);
    regenLoading = false;

    if (result.ok) {
      modalOpen = false;
      clearUser();
      window.location.href = '/';
    } else {
      modalError = result.error;
    }
  }
</script>

{#if $user?.apiKeyRotationRequired}
  <div class="rotation-warning">
    <strong>⚠ Security action required</strong>
    <p>Reset your credentials. Until you do, the relay rejects every API request and every Foundry connection.</p>
  </div>
{/if}

<div class="reset-row">
  <div>
    <span class="form-label">Reset All Credentials</span>
    <p class="reset-description">Deletes every scoped key, connection token, key-bound webhook and dashboard session. Every paired world must pair again. Use this only if you think a credential leaked.</p>
  </div>
  <button class="btn btn-sm btn-danger" onclick={openReset} disabled={regenLoading}>
    {regenLoading ? 'Resetting…' : 'Reset Credentials'}
  </button>
</div>

<ConfirmModal
  open={modalOpen}
  title="Reset All Credentials"
  message="The relay deletes all of these. You cannot undo this."
  confirmLabel={regenLoading ? 'Resetting…' : 'Reset Credentials'}
  dangerous={true}
  confirmDisabled={!password || regenLoading}
  onConfirm={handleReset}
  onCancel={() => modalOpen = false}
>
  <ul class="reset-list">
    <li>Every scoped key</li>
    <li>Every connection token, thus every paired world must pair again</li>
    <li>Every webhook that a scoped key owns</li>
    <li>Every dashboard session, thus you must sign in again</li>
  </ul>
  <label class="form-label" for="reset-password">Enter your password to confirm</label>
  <input
    class="form-input"
    type="password"
    id="reset-password"
    bind:value={password}
    autocomplete="current-password"
  />
  {#if modalError}
    <p class="modal-error">{modalError}</p>
  {/if}
</ConfirmModal>

<style>
  .rotation-warning {
    background: var(--color-warning-bg, #fff8e1);
    border: 1px solid var(--color-warning, #f39c12);
    border-radius: var(--radius-md);
    padding: 0.75rem 1rem;
    margin-bottom: 1rem;
    color: var(--color-warning-text, #856404);
  }

  .rotation-warning p {
    margin: 0.25rem 0 0;
    font-size: 0.875rem;
  }

  .reset-row {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
    flex-wrap: wrap;
  }

  .reset-description {
    margin: 0.25rem 0 0;
    font-size: 0.875rem;
    color: var(--color-text-muted, #666);
    max-width: 480px;
  }

  .reset-list {
    margin: 0;
    padding-left: 1.25rem;
    font-size: 0.875rem;
    color: var(--color-text-secondary, #6b7280);
  }

  .modal-error {
    margin: 0;
    font-size: 0.85rem;
    color: var(--color-danger, #e74c3c);
  }
</style>
