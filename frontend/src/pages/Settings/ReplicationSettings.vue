<template>
  <div class="p-4 space-y-6 overflow-auto custom-scroll custom-scroll-thumb1">
    <div class="flex items-center justify-between border-b dark:border-gray-800 pb-4">
      <div>
        <h3 class="text-base font-semibold text-gray-900 dark:text-gray-100">
          SQLite P2P Replication
        </h3>
        <p class="text-xs text-gray-600 dark:text-gray-400">
          Status:
          <span
            class="font-medium"
            :class="status.running ? 'text-green-600' : 'text-gray-500'"
          >
            {{ status.running ? 'Running' : 'Stopped' }}
          </span>
          <span v-if="status.running && status.local_endpoint">
            ({{ status.local_endpoint }})
          </span>
          · Peers: {{ status.peer_count }}
          <span v-if="status.last_sync_at"> · Last Sync: {{ status.last_sync_at }}</span>
        </p>
        <p v-if="status.last_error" class="text-xs text-red-600 mt-1">
          {{ status.last_error }}
        </p>
      </div>

      <div class="flex gap-2">
        <Button
          v-if="!status.running"
          type="primary"
          @click="handleStart"
        >
          Start Sync
        </Button>
        <Button
          v-else
          @click="handleStop"
        >
          Stop Sync
        </Button>
        <Button
          :disabled="!status.running"
          @click="handleSyncNow"
        >
          Sync Now
        </Button>
        <Button @click="handleVerifyIntegrity">
          Verify Ledger
        </Button>
      </div>
    </div>

    <div v-if="integrityMessage" class="text-xs px-3 py-2 rounded bg-gray-100 dark:bg-gray-800 text-gray-800 dark:text-gray-200">
      {{ integrityMessage }}
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div>
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300 mb-1">
          Node ID
        </label>
        <input
          v-model="replConfig.node_id"
          type="text"
          placeholder="e.g. desktop-office-1"
          class="w-full px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300 mb-1">
          Swarm Topic
        </label>
        <input
          v-model="replConfig.swarm_topic"
          type="text"
          placeholder="e.g. orez-books-company"
          class="w-full px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-gray-700 dark:text-gray-300 mb-1">
          Cross-LAN Discovery Mode
        </label>
        <select
          v-model="replConfig.cross_lan_mode"
          class="w-full px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700"
        >
          <option value="none">LAN Only (none)</option>
          <option value="dht">HyperDHT (dht)</option>
          <option value="nostr">Nostr Relay (nostr)</option>
          <option value="both">Both (both)</option>
        </select>
      </div>
      <div class="flex items-end gap-3">
        <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
          <input v-model="replConfig.enabled" type="checkbox" />
          Auto-start on database open
        </label>
        <Button type="primary" @click="handleSaveConfig">
          Save Config
        </Button>
      </div>
    </div>

    <div class="border-t dark:border-gray-800 pt-4 space-y-3">
      <h4 class="text-sm font-semibold text-gray-900 dark:text-gray-100">
        Configured Peers
      </h4>
      <div class="flex flex-wrap gap-2">
        <input
          v-model="newPeer.id"
          type="text"
          placeholder="Peer ID"
          class="px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700"
        />
        <input
          v-model="newPeer.endpoint"
          type="text"
          placeholder="host:port (e.g. 192.168.1.50:49736)"
          class="px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700 flex-1 min-w-[200px]"
        />
        <input
          v-model="newPeer.label"
          type="text"
          placeholder="Label (optional)"
          class="px-3 py-1.5 text-sm border rounded dark:bg-gray-900 dark:border-gray-700"
        />
        <Button type="primary" @click="handleAddPeer">
          Add Peer
        </Button>
      </div>

      <div v-if="!replConfig.peers || replConfig.peers.length === 0" class="text-xs text-gray-500">
        No peers configured yet.
      </div>
      <div v-else class="divide-y dark:divide-gray-800 border rounded dark:border-gray-800">
        <div
          v-for="peer in replConfig.peers"
          :key="peer.id"
          class="flex items-center justify-between px-3 py-2 text-sm"
        >
          <div>
            <span class="font-medium">{{ peer.id }}</span>
            <span class="text-gray-500 ml-2">{{ peer.endpoint }}</span>
            <span v-if="peer.label" class="text-xs text-gray-400 ml-2">({{ peer.label }})</span>
          </div>
          <Button @click="handleRemovePeer(peer.id)">Remove</Button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, reactive, ref } from 'vue';
import Button from 'src/components/Button.vue';
import {
  AddReplicationPeer,
  GetReplicationConfig,
  GetReplicationStatus,
  RemoveReplicationPeer,
  SaveReplicationConfig,
  StartReplication,
  StopReplication,
  TriggerReplicationSync,
  VerifyReplicationIntegrity,
} from '../../../wailsjs/go/main/App';
import { config, replication } from '../../../wailsjs/go/models';
import { EventsOff, EventsOn } from '../../../wailsjs/runtime/runtime';

const replConfig = reactive<config.ReplicationConfig>(
  new config.ReplicationConfig({
    enabled: false,
    node_id: '',
    swarm_topic: '',
    cross_lan_mode: 'none',
    cdc_interval_ms: 150,
    peers: [],
  })
);

const status = ref<replication.Status>(
  new replication.Status({
    running: false,
    node_id: '',
    swarm_topic: '',
    local_endpoint: '',
    peer_count: 0,
  })
);

const newPeer = reactive({ id: '', endpoint: '', label: '' });
const integrityMessage = ref('');

async function loadState() {
  try {
    const cfg = await GetReplicationConfig();
    Object.assign(replConfig, cfg);
    status.value = await GetReplicationStatus();
  } catch {
    // Ignore when running outside Wails runtime
  }
}

async function handleSaveConfig() {
  await SaveReplicationConfig(new config.ReplicationConfig(replConfig));
  await loadState();
}

async function handleStart() {
  await StartReplication();
  await loadState();
}

async function handleStop() {
  await StopReplication();
  await loadState();
}

async function handleSyncNow() {
  const count = await TriggerReplicationSync();
  integrityMessage.value = `Synced ${count} pending change(s).`;
  await loadState();
}

async function handleVerifyIntegrity() {
  const report = await VerifyReplicationIntegrity();
  integrityMessage.value = report.valid
    ? 'Ledger integrity verified: all entries balanced and 0 foreign-key violations.'
    : `Integrity issue: ${report.unbalanced_references?.length ?? 0} unbalanced ref(s), ${report.foreign_key_violations} FK violation(s).`;
}

async function handleAddPeer() {
  if (!newPeer.id || !newPeer.endpoint) return;
  await AddReplicationPeer(new config.PeerConfig({ ...newPeer }));
  newPeer.id = '';
  newPeer.endpoint = '';
  newPeer.label = '';
  await loadState();
}

async function handleRemovePeer(id: string) {
  await RemoveReplicationPeer(id);
  await loadState();
}

onMounted(() => {
  loadState();
  EventsOn('replication:status', (st: replication.Status) => {
    status.value = st;
  });
});

onUnmounted(() => {
  EventsOff('replication:status');
});
</script>
