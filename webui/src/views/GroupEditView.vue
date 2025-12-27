<template>
  <section class="group-edit">
      <ErrorMsg v-if="errormsg" :msg="errormsg" />

      <div class="field">
        <label>Members</label>
        <ul class="members" :key="membersKey">
          <li v-for="m in visibleMembers" :key="m.id">
            <span class="pill">@{{ m.username }}</span>
          </li>
        </ul>
      </div>

      <div class="field">
        <label>Current Name</label>
        <div class="dim">{{ group.name || group.displayName || '—' }}</div>
      </div>

      <div class="field">
        <label>New Name</label>
        <div class="add-row">
          <input v-model="newName" class="input" placeholder="Enter new group name" />
          <button class="btn" :disabled="!canRename || renaming" @click="updateName">
            {{ renaming ? 'Updating…' : 'Update Name' }}
          </button>
        </div>
      </div>

      <div class="field">
        <label>Group Photo</label>
        <div class="photo-row">
          <img v-if="currentPhoto" :src="currentPhoto" alt="Group" class="avatar" @click="openPhotoPicker" style="cursor: pointer;" title="Click to change photo" />
          <input ref="photoInput" type="file" accept="image/*" @change="handlePhoto" style="display: none;" />
          <button class="btn" :disabled="!newPhoto || updatingPhoto" @click="updatePhoto">
            {{ updatingPhoto ? 'Updating…' : 'Update Photo' }}
          </button>
        </div>
      </div>

      <div class="field">
        <label>Add Member</label>
        <div class="add-row">
          <input v-model="searchQuery" class="input" placeholder="Search users..." @input="searchUsers" />
          <button class="btn btn-add" :disabled="selectedUsers.length === 0 || adding" @click="addSelectedMembers">{{ adding ? 'Adding…' : 'Add' }}</button>
        </div>
        <div v-if="searchQuery.length > 0 && searchResults.length === 0 && !adding" class="no-results">
          No users found
        </div>
        <div v-if="searchResults.length > 0" class="search-results">
          <label v-for="user in searchResults" :key="user.id" class="user-item">
            <input type="checkbox" :value="user" v-model="selectedUsers" class="user-checkbox" />
            <span class="user-name">@{{ user.username }}</span>
          </label>
        </div>
      </div>

      <div class="field actions-footer">
        <button class="btn btn-done" @click="done">Done</button>
      </div>
  </section>
  <div v-if="success" class="success">Saved successfully.</div>
</template>

<script>
import ErrorMsg from '@/components/ErrorMsg.vue';

export default {
  name: 'GroupEditView',
  components: { ErrorMsg },
  props: {
    groupIdProp: { type: String, default: null },
    embedded: { type: Boolean, default: false }
  },
  data() {
    return {
      group: {},
      members: [],
      membersKey: 0,
      newName: '',
      newPhoto: '',
      memberUsername: '',
      searchQuery: '',
      searchResults: [],
      selectedUsers: [],
      renaming: false,
      updatingPhoto: false,
      adding: false,
      errormsg: null,
      success: false,
      hasChanges: false,
    };
  },
  computed: {
    groupId() {
      return this.groupIdProp || this.$route.params.groupId;
    },
    currentUserId() {
      return localStorage.getItem('userId') || '';
    },
    visibleMembers() {
      try { return (this.members || []).filter(m => m.id !== this.currentUserId); } catch { return []; }
    },
    currentPhoto() {
      const b64 = this.group?.profilePhoto || '';
      if (b64) return 'data:image/png;base64,' + b64;
      const name = this.group?.name || this.group?.displayName || 'Group';
      return this.letterAvatar(name, 80);
    },
    canRename() {
      const v = this.newName?.trim();
      const currentName = this.group?.name || this.group?.displayName || '';
      return !!v && v.length >= 1 && v.length <= 50 && v !== currentName;
    },
    canAdd() {
      const v = (this.memberUsername || '').trim();
      const myName = localStorage.getItem('username') || '';
      return !!v && v.length >= 3 && v.length <= 16 && v.toLowerCase() !== myName.toLowerCase();
    },
  },
  methods: {
    letterAvatar(name, size = 80) {
      try {
        const letter = (String(name || '').trim().charAt(0) || '?').toUpperCase();
        const bg = '#0f172a';
        const fg = '#00e5ff';
        const svg = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns='http://www.w3.org/2000/svg' width='${size}' height='${size}' viewBox='0 0 ${size} ${size}'>
  <rect width='100%' height='100%' rx='${Math.floor(size/2)}' ry='${Math.floor(size/2)}' fill='${bg}'/>
  <text x='50%' y='53%' dominant-baseline='middle' text-anchor='middle' fill='${fg}' font-family='Segoe UI, Roboto, sans-serif' font-weight='700' font-size='${Math.floor(size*0.5)}'>${letter}</text>
</svg>`;
        return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg);
      } catch { return '/nopfp.png'; }
    },
    async load() {
      this.errormsg = null;
      try {
        const token = localStorage.getItem('token');
        const res = await this.$axios.get(`/conversations/${this.groupId}`, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.group = res.data || {};
        await this.loadMembers();
      } catch (e) {
        this.errormsg = 'Failed to load group';
      }
    },
    async loadMembers() {
      try {
        const token = localStorage.getItem('token');
        const res = await this.$axios.get(`/conversations/${this.groupId}/members`, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.members = res.data || [];
        this.membersKey++;
      } catch (e) {
      }
    },
    async updateName() {
      if (!this.canRename || this.renaming) return;
      this.renaming = true;
      this.errormsg = null;
      this.success = false;
      try {
        const token = localStorage.getItem('token');
        await this.$axios.put(`/groups/${this.groupId}/name`, { newName: this.newName.trim() }, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.success = true;
        this.hasChanges = true;
        this.newName = '';
        await this.load();
      } catch (e) {
        this.errormsg = e?.response?.data?.error || 'Failed to update name';
      } finally {
        this.renaming = false;
      }
    },
    handlePhoto(e) {
      const file = e?.target?.files?.[0];
      if (!file) { this.newPhoto = ''; return; }
      if (!file.type.startsWith('image/')) {
        this.errormsg = 'Please select an image file.';
        return;
      }
      const max = 10 * 1024 * 1024;
      if (file.size > max) { this.errormsg = 'Image too large (max 10MB)'; if (e?.target) e.target.value=''; return; }
      const reader = new FileReader();
      reader.onload = () => {
        const result = reader.result || '';
        this.newPhoto = typeof result === 'string' && result.includes(',') ? result.split(',')[1] : result;
      };
      reader.onerror = () => { this.errormsg = 'Error reading file.' };
      reader.readAsDataURL(file);
    },
    async updatePhoto() {
      if (!this.newPhoto || this.updatingPhoto) return;
      this.updatingPhoto = true;
      this.errormsg = null;
      this.success = false;
      try {
        const token = localStorage.getItem('token');
        await this.$axios.put(`/groups/${this.groupId}/photo`, { groupPhoto: this.newPhoto }, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.success = true;
        this.hasChanges = true;
        this.newPhoto = '';
        await this.load();
      } catch (e) {
        this.errormsg = e?.response?.data?.error || 'Failed to update photo';
      } finally {
        this.updatingPhoto = false;
      }
    },
    async addMember() {
      if (!this.canAdd || this.adding) return;
      this.adding = true;
      this.errormsg = null;
      this.success = false;
      try {
        const token = localStorage.getItem('token');
        await this.$axios.post(`/groups/${this.groupId}`, { username: this.memberUsername.trim() }, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.success = true;
        this.memberUsername = '';
        await this.loadMembers();
      } catch (e) {
        this.errormsg = e?.response?.data?.error || 'Failed to add member';
      } finally {
        this.adding = false;
      }
    },
    openPhotoPicker() {
      this.$refs.photoInput?.click();
    },
    done() {
      if (this.embedded) {
        this.$emit('close', { convId: this.groupId, updated: this.hasChanges });
        return;
      }
      this.$router.push({ path: '/home', query: { conv: this.groupId } });
    },
    async searchUsers() {
      const query = (this.searchQuery || '').trim();
      if (query.length < 1) {
        this.searchResults = [];
        this.selectedUsers = [];
        return;
      }
      try {
        const token = localStorage.getItem('token');
        if (!token) {
          console.error('No auth token found');
          this.errormsg = 'Authentication required';
          return;
        }
        const res = await this.$axios.get(`/searchby?user=${encodeURIComponent(query)}`, { headers: { Authorization: `Bearer ${token}` } });
        console.log('Search response:', res.data);
        const users = res.data?.users || [];
        console.log('Found users:', users);
        const currentUserId = localStorage.getItem('userId');
        const currentUsername = localStorage.getItem('username');
        this.searchResults = users.filter(u => {
          const userId = u.id || u.ID;
          const username = u.username || u.Username;
          if (String(userId) === String(currentUserId)) return false;
          if (username && currentUsername && username.toLowerCase() === currentUsername.toLowerCase()) return false;
          return !this.members.some(m => {
            const mId = m.id || m.ID;
            const mUsername = m.username || m.Username;
            return String(mId) === String(userId) || (username && mUsername && username.toLowerCase() === mUsername.toLowerCase());
          });
        });
        console.log('Filtered results:', this.searchResults);
      } catch (e) {
        console.error('Search error:', e);
        this.errormsg = e?.response?.data?.error || 'Search failed';
        this.searchResults = [];
      }
    },
    async addSelectedMembers() {
      if (this.adding || this.selectedUsers.length === 0) return;
      this.adding = true;
      this.errormsg = null;
      this.success = false;
      
      let addedCount = 0;
      let failedCount = 0;
      
      try {
        const token = localStorage.getItem('token');
        for (const user of this.selectedUsers) {
          try {
            await this.$axios.post(`/groups/${this.groupId}`, { username: user.username.trim() }, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
            addedCount++;
          } catch (e) {
            failedCount++;
            console.error(`Failed to add ${user.username}:`, e);
          }
        }
        
        if (addedCount > 0) {
          this.success = true;
          this.hasChanges = true;
          this.searchQuery = '';
          this.searchResults = [];
          this.selectedUsers = [];
          await this.loadMembers();
        }
        
        if (failedCount > 0) {
          this.errormsg = `Added ${addedCount} member(s), failed ${failedCount}`;
        }
      } catch (e) {
        this.errormsg = e?.response?.data?.error || 'Failed to add members';
      } finally {
        this.adding = false;
      }
    },
  },
  mounted() {
    this.load();
  },
  watch: {
    success(val) {
      if (val) {
        setTimeout(() => {
          this.success = false;
        }, 3000);
      }
    }
  }
};
</script>

<style scoped>

.group-edit {
  background: var(--bg-alt);
  color: var(--text);
  padding: 1rem;
  display: grid;
  gap: 1rem;
  width: min(960px, calc(100% - 2rem));
  margin: 0 auto;
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 10px 30px rgba(0,0,0,.35);
}


.top {
  border-bottom: 1px solid var(--border);
  padding: 0;
  margin: 0;
}
.title {
  margin: 0;
  padding: 0;
  font-weight: 800;
  font-size: clamp(1.1rem, 1rem + .6vw, 1.5rem);
  line-height: 1.2;
}

.field { display: grid; gap: .35rem; }
label { font-weight: 600; }
.dim { color: var(--text-dim); }

.members {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: .5rem;
}

.pill {
  display: inline-block;
  background: var(--bg);
  color: var(--accent);
  border: 1px solid var(--accent);
  border-radius: 20px;
  padding: .35rem .75rem;
  font-size: 0.9rem;
  font-weight: 500;
}

.input {
  background: var(--bg-hover);
  border: 1px solid var(--border);
  color: var(--text);
  border-radius: var(--radius);
  padding: .6rem .7rem;
  transition: .15s ease;
}
.input::placeholder { color: var(--text-dim); }
.input:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 8px var(--accent);
  background: #2d2d2d;
}
.input.invalid {
  border-color: #ef4444;
  box-shadow: 0 0 8px rgba(239,68,68,.35);
}

.actions {
  margin-top: .4rem;
  display: flex;
  gap: .6rem;
}


.photo-row {
  display: flex;
  gap: 1rem;
  align-items: center;
}
.avatar {
  width: 80px; height: 80px;
  border-radius: 50%;
  object-fit: cover;
  background: var(--bg);
  border: 2px solid var(--accent-alt);
  box-shadow: 0 0 10px var(--accent-alt);
  transition: transform .15s ease, box-shadow .15s ease;
}
.avatar:hover {
  transform: scale(1.05);
  box-shadow: 0 0 16px var(--accent);
}

.add-row {
  display: flex;
  gap: .75rem;
  align-items: center;
}
.add-row .input {
  flex: 1;
}
.btn-add {
  flex-shrink: 0;
  min-width: 80px;
}

.btn-add-user {
  flex-shrink: 0;
  min-width: 60px;
  padding: .4rem .6rem;
  font-size: 0.85rem;
}

.search-results {
  margin-top: .5rem;
  background: var(--bg-hover);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  max-height: 200px;
  overflow-y: auto;
}

.no-results {
  margin-top: .5rem;
  padding: .8rem;
  background: var(--bg-hover);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  color: var(--text-dim);
  text-align: center;
  font-size: 0.9rem;
}

.user-item {
  display: flex;
  justify-content: flex-start;
  align-items: center;
  gap: .75rem;
  padding: .6rem .8rem;
  border-bottom: 1px solid var(--border);
  transition: background .15s ease;
  cursor: pointer;
}

.user-item:last-child {
  border-bottom: none;
}

.user-item:hover {
  background: var(--bg);
}

.user-checkbox {
  appearance: none;
  -webkit-appearance: none;
  width: 18px;
  height: 18px;
  cursor: pointer;
  flex-shrink: 0;
  border: 2px solid var(--accent);
  border-radius: 4px;
  background: var(--bg);
  position: relative;
  transition: all .2s ease;
}

.user-checkbox:hover {
  border-color: var(--accent-alt);
  box-shadow: 0 0 8px rgba(0, 229, 255, 0.3);
}

.user-checkbox:checked {
  background: var(--accent);
  border-color: var(--accent);
}

.user-checkbox:checked::after {
  content: '✓';
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: var(--bg);
  font-size: 14px;
  font-weight: bold;
}

.user-name {
  color: var(--text);
  font-weight: 500;
  flex: 1;
}

.btn-done {
  min-width: 96px;
  padding: .3rem 1rem;
  border-radius: 16px;
}


.btn {
  appearance: none;
  cursor: pointer;
  background: var(--bg);
  color: var(--accent);
  border: 2px solid var(--accent);
  border-radius: var(--radius);
  padding: .55rem .85rem;
  transition: background .15s ease, transform .06s ease, box-shadow .15s ease;
}
.btn:hover { background: color-mix(in oklab, var(--bg) 85%, var(--accent) 15%); transform: translateY(-1px); box-shadow: 0 0 8px var(--accent); }
.btn:active { transform: translateY(0); }
.btn[disabled] { opacity: .6; cursor: not-allowed; }

.btn-primary {
  background: linear-gradient(90deg, var(--accent), var(--accent-alt));
  color: #0b0f17;
  border: 1px solid color-mix(in oklab, var(--accent) 60%, var(--accent-alt) 40%);
  box-shadow: 0 0 10px var(--accent), 0 0 16px var(--accent-alt);
}
.btn-primary:hover { filter: saturate(1.05) brightness(1.03); }

.actions-footer {
  margin-top: .5rem;
  display: flex;
  justify-content: center;
}

.success {
  position: fixed;
  bottom: 2rem;
  left: 50%;
  transform: translateX(-50%);
  max-width: 760px;
  width: fit-content;
  padding: .6rem 1.2rem;
  border-radius: var(--radius);
  border: 1px solid color-mix(in oklab, #16a34a 60%, var(--border) 40%);
  background: color-mix(in oklab, var(--bg) 80%, #16a34a 20%);
  color: #eaffea;
  box-shadow: 0 0 10px rgba(22,163,74,.25);
  font-weight: 600;
  text-align: center;
  z-index: 9999;
}

.members { list-style: none; padding-left: 0; display: flex; gap: .5rem; flex-wrap: wrap; }
.pill { background: var(--bg-hover); border: 1px solid var(--border); border-radius: 999px; padding: .2rem .6rem; }
.you { color: var(--text-dim); margin-left: .25rem; }


@media (max-width: 640px) {
  .photo-row { grid-template-columns: 1fr; justify-items: start; }
  .avatar { width: 72px; height: 72px; border-radius: 50%; }
}
</style>
