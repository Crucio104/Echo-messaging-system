<template>
  <section class="group-create">
    <header class="page-header">
      <div>
        <h1 class="title">Create Group</h1>
      </div>
    </header>

    <div class="grid">
      <div class="card panel">
        <ErrorMsg v-if="errormsg" :msg="errormsg" />

        <!-- Top-centered photo selector -->
        <div class="photo-select" @click="$refs.photoInput?.click()" title="Click to select group image">
          <input ref="photoInput" type="file" accept="image/*" @change="handlePhoto" class="sr-only" />
          <div class="photo-wrap">
            <div class="photo-avatar" :style="{ backgroundImage: 'url(' + photoPreview + ')' }"></div>
            <div class="photo-overlay">Click to change</div>
          </div>
        </div>

        <div class="field">
          <label for="groupName">Group name</label>
          <div class="input-wrap">
            <input
              v-model="groupName"
              id="groupName"
              type="text"
              class="input"
              placeholder="e.g. Weekend crew"
              maxlength="64"
            />
            <span class="count">{{ groupName.length }}/64</span>
          </div>
          <p class="hint bad" v-if="nameError">{{ nameError }}</p>
        </div>

        <div class="field">
          <label>Add members</label>
          <div class="search-row">
            <input
              v-model="userSearch"
              class="input"
              placeholder="Search users..."
              @input="searchUsers"
            />
          </div>

          <div class="search-status">
            <div class="status" v-if="searching">Searching...</div>
            <div class="status" v-else-if="!searching && (userSearch || '').trim().length > 0 && searchResults.length === 0 && !searchError">No user found</div>
            <div class="status error" v-else-if="searchError">{{ searchError }}</div>
          </div>

          <div class="search-results" v-if="searchResults.length">
            <div class="user-row" v-for="user in searchResults" :key="user.id">
              <div class="avatar">{{ getInitial(user.username) }}</div>
              <div class="user-info">
                <div class="name">{{ user.username }}</div>
              </div>
              <button type="button" class="btn small" @click="addMember(user)">Add</button>
            </div>
          </div>

          <div class="chips" v-if="members.length">
            <span class="chip" v-for="member in members" :key="member.id">
              {{ member.username }}
              <button type="button" class="remove" @click="removeMember(member)">×</button>
            </span>
          </div>
          
        </div>

        <div class="actions">
          <button
            class="btn btn-primary"
            @click="createGroup"
            :disabled="!canCreate || isSubmitting"
          >
            {{ isSubmitting ? 'Creating...' : 'Create group' }}
          </button>
        </div>
        <div v-if="success" class="success-msg">Group created!</div>
      </div>
    </div>
  </section>
</template>

<script>
import ErrorMsg from '@/components/ErrorMsg.vue';

export default {
  name: "GroupCreateView",
  components: { ErrorMsg },
  data() {
    return {
      groupName: "",
      groupPhoto: "",
      photoName: "",
      userSearch: "",
      searchResults: [],
      searchError: null,
      searching: false,
      searchTimer: null,
      members: [],
      errormsg: null,
      success: false,
      isSubmitting: false,
      currentUserId: localStorage.getItem('userId') || '',
      nameError: '',
    };
  },
  computed: {
    canCreate() {
      return this.groupName.trim().length >= 1 && this.members.length > 0;
    },
    photoPreview() {
      if (this.groupPhoto) {
        return `data:image/png;base64,${this.groupPhoto}`;
      }
      return this.letterAvatar(this.groupName || 'G');
    }
  },
  methods: {
    letterAvatar(name, size = 96) {
      try {
        const letter = (String(name || '').trim().charAt(0) || '?').toUpperCase();
        const bg = '#0f172a';
        const fg = '#00e5ff';
        const svg = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns='http://www.w3.org/2000/svg' width='${size}' height='${size}' viewBox='0 0 ${size} ${size}'>
  <defs>
    <linearGradient id='grad' x1='0%' y1='0%' x2='100%' y2='100%'>
      <stop offset='0%' stop-color='#00e5ff'/>
      <stop offset='100%' stop-color='#7cf2d4'/>
    </linearGradient>
  </defs>
  <rect width='100%' height='100%' rx='${Math.floor(size/2)}' ry='${Math.floor(size/2)}' fill='url(#grad)'/>
  <text x='50%' y='53%' dominant-baseline='middle' text-anchor='middle' fill='${bg}' font-family='Segoe UI, Roboto, sans-serif' font-weight='800' font-size='${Math.floor(size*0.48)}'>${letter}</text>
</svg>`;
        return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg);
      } catch {
        return '/nopfp.png';
      }
    },
    getInitial(name) {
      if (!name || typeof name !== 'string') return '?';
      return name.trim().charAt(0).toUpperCase();
    },
    handlePhoto(e) {
      const file = e?.target?.files?.[0];
      if (!file) { this.groupPhoto = ""; this.photoName = ""; return; }
      if (!file.type.startsWith('image/')) { this.errormsg = 'Please select an image file'; return; }
      const max = 10 * 1024 * 1024;
      if (file.size > max) { this.errormsg = 'Image too large (max 10MB)'; if (e?.target) e.target.value=''; return; }
      const reader = new FileReader();
      reader.onload = () => {
        const result = reader.result || '';
        const b64 = typeof result === 'string' && result.includes(',') ? result.split(',')[1] : result;
        this.groupPhoto = b64;
        this.photoName = file.name || '';
      };
      reader.onerror = () => { this.errormsg = 'Failed to read file'; };
      reader.readAsDataURL(file);
    },
    async searchUsers() {
      const q = (this.userSearch || '').trim();
      if (this.searchTimer) clearTimeout(this.searchTimer);
      if (!q) {
        this.searchResults = [];
        this.searchError = null;
        this.searching = false;
        return;
      }
      this.searchError = null;
      this.searching = true;
      this.searchTimer = setTimeout(async () => {
        try {
          const token = localStorage.getItem('token');
          const res = await this.$axios.get(`/searchby?user=${encodeURIComponent(q)}`, {
            headers: { Authorization: `Bearer ${token}` }
          });
          const all = res.data?.users || [];
          this.searchResults = all.filter(u => u.id !== this.currentUserId && !this.members.find(m => m.id === u.id));
        } catch (e) {
          this.searchError = "User search failed";
        } finally {
          this.searching = false;
        }
      }, 250);
    },
    addMember(user) {
      if (user?.id === this.currentUserId) return;
      if (!this.members.find(m => m.id === user.id)) {
        this.members.push(user);
      }
    },
    removeMember(user) {
      this.members = this.members.filter(m => m.id !== user.id);
    },
    async createGroup() {
      this.errormsg = null;
      this.success = false;
      this.isSubmitting = true;
      this.nameError = '';
      if (this.groupName.trim().length === 0) {
        this.nameError = 'Group name is required';
        this.isSubmitting = false;
        return;
      }
      try {
        const token = localStorage.getItem('token');
        const payload = {
          groupName: this.groupName,
          members: this.members.map(m => m.id).filter(id => id && id !== this.currentUserId),
          groupPhoto: this.groupPhoto || undefined,
        };
        const res = await this.$axios.post('/groups', payload, {
          headers: { Authorization: `Bearer ${token}` }
        });
        this.success = true;
        this.groupName = "";
        this.groupPhoto = "";
        this.photoName = "";
        this.members = [];
        const convId = res?.data?.id || res?.data?.conversationId;
        if (convId) this.$router.push(`/home?conv=${convId}`);
      } catch (e) {
        this.errormsg = "Failed to create group";
      } finally {
        this.isSubmitting = false;
      }
    }
  }
};
</script>

<style scoped>
.group-create {
  background: radial-gradient(circle at 20% 20%, rgba(0,229,255,0.08), transparent 32%),
              radial-gradient(circle at 80% 0%, rgba(124,242,212,0.08), transparent 28%),
              var(--bg);
  color: var(--text);
  min-height: calc(100vh - 120px);
  padding: 1.5rem 1.6rem 1.8rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1rem;
}

.page-header { border-bottom: none; padding-bottom: 0; margin-bottom: .5rem; text-align: center; }
.title { margin: 0; font-size: clamp(1.1rem, 1rem + .6vw, 1.6rem); font-weight: 800; }
.subtitle { margin: 0; color: var(--text-dim); font-size: .95rem; }
.photo-select { display: flex; justify-content: center; margin-bottom: 1rem; }
.photo-wrap { position: relative; }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0,0,0,0); border: 0; }
.photo-avatar {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  background-size: cover;
  background-position: center;
  border: 2px solid color-mix(in oklab, var(--border) 70%, var(--accent) 30%);
  box-shadow: 0 8px 18px rgba(0,0,0,0.25);
  cursor: pointer;
}
.photo-overlay {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: rgba(0,0,0,0.35);
  color: #fff;
  font-weight: 700;
  opacity: 0;
  transition: opacity .15s ease;
  pointer-events: none;
}
.photo-wrap:hover .photo-overlay { opacity: 1; }
.photo-avatar:hover { box-shadow: 0 10px 22px rgba(0,0,0,0.28); }

.grid { display: grid; gap: .75rem; width: min(1280px, 100%); }

.card {
  max-width: 1280px;
  margin: 0 auto;
  background: linear-gradient(180deg, rgba(255,255,255,0.05), rgba(255,255,255,0.02));
  border: 1px solid color-mix(in oklab, var(--border) 70%, var(--accent) 30%);
  border-radius: 20px;
  padding: 1.5rem 1.75rem 1.5rem;
  box-shadow: 0 16px 38px rgba(0,0,0,.32), 0 0 20px rgba(0,229,255,.16);
  margin-top: .15rem;
  transition: transform .18s ease, box-shadow .2s ease;
  text-align: center;
}
.card:hover { transform: translateY(-2px); box-shadow: 0 20px 46px rgba(0,0,0,.34), 0 0 22px rgba(0,229,255,.18); }

.field { display: grid; gap: .35rem; }
label { font-weight: 700; color: var(--text); }
.hint { font-size: .9rem; color: var(--text-dim); }
.hint.bad { color: #ffb0b0; }

.input-wrap { position: relative; display: flex; align-items: center; }
.count { margin-left: auto; color: var(--text-dim); font-size: .85rem; }

.input {
  background: var(--bg-hover);
  border: 1px solid var(--border);
  color: var(--text);
  border-radius: var(--radius);
  padding: .6rem .7rem;
  transition: .15s ease;
  width: 100%;
}
.input::placeholder { color: var(--text-dim); }
.input:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 8px var(--accent);
  background: #2d2d2d;
}
.input.invalid { border-color: #ef4444; box-shadow: 0 0 8px rgba(239,68,68,.35); }

.upload {
  display: grid;
  grid-template-columns: auto 1fr;
  align-items: center;
  gap: 1rem;
  background: color-mix(in oklab, var(--bg-hover) 85%, var(--accent) 15%);
  border: 1px dashed color-mix(in oklab, var(--border) 70%, var(--accent) 30%);
  border-radius: calc(var(--radius) + 4px);
  padding: .95rem 1.05rem;
}
.upload input { display: none; }
.upload-controls { display: grid; gap: .25rem; align-items: center; }
.file-name { color: var(--text-dim); font-size: .95rem; }
.hint.tiny { font-size: .82rem; color: var(--text-dim); }

.photo-preview {
  width: 80px;
  height: 80px;
  border-radius: 18px;
  background-size: cover;
  background-position: center;
  border: 1px solid color-mix(in oklab, var(--border) 70%, var(--accent) 30%);
  box-shadow: 0 8px 18px rgba(0,0,0,0.25);
}

.search-row { display: flex; align-items: center; gap: .6rem; }
.search-status { display: flex; justify-content: center; margin-top: .4rem; }
.search-status .status { text-align: center; }
.search-row .input { flex: 1 1 auto; }
.status { font-size: .9rem; color: var(--text-dim); }
.status.error { color: #ffb0b0; }

.search-results { display: grid; gap: .5rem; margin-top: .6rem; }
.user-row {
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: .75rem;
  padding: .6rem .75rem;
  background: var(--bg-hover);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}
.avatar {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--accent), var(--accent-alt));
  display: grid;
  place-items: center;
  font-weight: 800;
  color: #04111f;
}
.user-info .name { font-weight: 700; color: var(--text); }

.chips { display: flex; flex-wrap: wrap; gap: .5rem; margin-top: .6rem; justify-content: center; }
.chip {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  padding: .35rem .55rem;
  border-radius: 999px;
  background: var(--bg-hover);
  border: 1px solid var(--border);
}
.chip .remove {
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  font-size: 1.05rem;
  padding: 0 .1rem;
}
.chip .remove:hover { color: var(--accent); }

.actions {
  display: flex; justify-content: center; gap: .6rem;
  margin-top: 1.25rem;
}
.btn {
  appearance: none; cursor: pointer;
  background: color-mix(in oklab, var(--bg) 85%, var(--accent) 15%);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: .6rem .9rem;
  transition: background .15s ease, transform .06s ease, box-shadow .15s ease;
}
.btn:hover { background: var(--bg-hover); transform: translateY(-1px); }
.btn:active { transform: translateY(0); }
.btn[disabled] { opacity: .6; cursor: not-allowed; }
.btn.btn-primary {
  background: var(--bg-alt);
  color: var(--accent);
  border: 1px solid var(--accent);
  box-shadow: 0 0 10px rgba(0,229,255,0.18);
}
.btn.btn-primary:hover {
  background: color-mix(in oklab, var(--bg-alt) 75%, var(--accent) 25%);
  box-shadow: 0 0 14px rgba(0,229,255,0.28);
}
.btn.ghost {
  background: transparent;
  border: 1px dashed var(--border);
  color: var(--text);
}
.btn.small {
  padding: .45rem .7rem;
  border-radius: 12px;
}

.success-msg {
  margin-top: .65rem;
  color: var(--accent);
  font-weight: 700;
}
</style>
