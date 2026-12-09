<script lang="ts">
  import { user, clearUser } from '../../lib/auth';
  import { exportData, deleteAccount } from '../../lib/api';
  import ConfirmModal from '../ui/ConfirmModal.svelte';

  interface Props {
    onAccountDeleted: () => void;
  }

  let { onAccountDeleted }: Props = $props();

  let exportLoading = $state(false);
  let exportError = $state('');
  let modalOpen = $state(false);
  let deleteLoading = $state(false);
  let confirmEmail = $state('');
  let password = $state('');
  let modalError = $state('');

  async function handleExport() {
    exportLoading = true;
    exportError = '';
    const result = await exportData();
    exportLoading = false;

    if (result.ok) {
      const blob = new Blob([JSON.stringify(result.data, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'my-foundry-api-data.json';
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
    } else {
      exportError = 'The export failed. Try again in a moment.';
    }
  }

  function openDelete() {
    confirmEmail = '';
    password = '';
    modalError = '';
    modalOpen = true;
  }

  async function handleDelete() {
    if (confirmEmail !== $user?.email) {
      modalError = 'The email address does not match.';
      return;
    }

    deleteLoading = true;
    const result = await deleteAccount(confirmEmail, password);
    deleteLoading = false;

    if (result.ok) {
      modalOpen = false;
      clearUser();
      onAccountDeleted();
    } else {
      modalError = result.error;
    }
  }
</script>

<div class="privacy-section">
  <h3 class="section-title">Data & Privacy</h3>
  <p class="text-muted mb-1" style="font-size: 0.85rem;">
    Export your data or delete your account.
  </p>
  <div class="flex gap-1 flex-wrap">
    <button class="btn btn-secondary btn-sm" onclick={handleExport} disabled={exportLoading}>
      {exportLoading ? 'Exporting…' : 'Export My Data'}
    </button>
    <button class="btn btn-danger btn-sm" onclick={openDelete}>
      Delete Account
    </button>
  </div>
  {#if exportError}
    <p class="action-error">{exportError}</p>
  {/if}
</div>

<ConfirmModal
  open={modalOpen}
  title="Delete Account"
  message="The relay deletes all your data permanently. You cannot undo this."
  confirmLabel={deleteLoading ? 'Deleting…' : 'Delete Account'}
  dangerous={true}
  confirmDisabled={!confirmEmail || !password || deleteLoading}
  onConfirm={handleDelete}
  onCancel={() => modalOpen = false}
>
  <label class="form-label" for="delete-email">Enter your email address to confirm</label>
  <input
    class="form-input"
    type="email"
    id="delete-email"
    bind:value={confirmEmail}
    autocomplete="off"
  />
  <label class="form-label" for="delete-password">Enter your password to confirm</label>
  <input
    class="form-input"
    type="password"
    id="delete-password"
    bind:value={password}
    autocomplete="current-password"
  />
  {#if modalError}
    <p class="action-error">{modalError}</p>
  {/if}
</ConfirmModal>

<style>
  .section-title {
    font-size: 0.95rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
  }

  .action-error {
    margin: 0.5rem 0 0;
    font-size: 0.85rem;
    color: var(--color-danger, #e74c3c);
  }
</style>
