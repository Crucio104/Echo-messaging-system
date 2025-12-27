<script>
import ErrorMsg from '@/components/ErrorMsg.vue';
import ConvView from './ConvView.vue';
import SearchView from './SearchView.vue';

export default {
	name: 'HomeView',
	components: { ErrorMsg, ConvView, SearchView },
	data() {
		return {
			errormsg: null,
			loading: false,
			conversations: [],
			selectedConvId: null,
			userId: localStorage.getItem('userId') || null,
			searchQuery: '',
			forwardMode: { active: false, fromConvId: '', messageId: '', search: '', suggestions: [], loading: false, timer: null },
			searchModalOpen: false,
			pollingInterval: null,
		}
	},
	computed: {
		hasConversations() {
			return Array.isArray(this.conversations) && this.conversations.length > 0;
		},
		sortedConversations() {
			const arr = Array.isArray(this.conversations) ? [...this.conversations] : [];
			const tsOf = (c) => {
				try {
					const lm = c?.lastMessage || c?.LastMessage || {};
					const t1 = lm?.timestamp ? new Date(lm.timestamp).getTime() : NaN;
					const t2 = c?.createdAt ? new Date(c.createdAt).getTime() : NaN;
					const t3 = c?.CreatedAt ? new Date(c.CreatedAt).getTime() : NaN;
					const t4 = c?._snapshotLastTs || NaN;
					return [t1, t2, t3, t4].find(v => Number.isFinite(v)) || 0;
				} catch { return 0; }
			};
			arr.sort((a,b) => tsOf(b) - tsOf(a));
			return arr;
		},
		filteredSortedConversations() {
			const query = (this.searchQuery || '').trim().toLowerCase();
			if (!query) return this.sortedConversations;
			return this.sortedConversations.filter(c => {
				const name = (c.name || '').toLowerCase();
				return name.includes(query);
			});
		}
	},
	methods: {
		letterAvatar(name, size = 64) {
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
		async refresh(showLoading = true) {
			if (showLoading) {
				this.loading = true;
			}
			this.errormsg = null;
			try {
				const token = localStorage.getItem('token');
				const response = await this.$axios.get('/conversations', token ? { headers: { Authorization: `Bearer ${token}` } } : {});
				const serverConvs = response.data || [];
				let merged = Array.isArray(serverConvs) ? [...serverConvs] : [];
				try {
					const raw = localStorage.getItem('leftConversations') || '{}';
					const map = JSON.parse(raw) || {};
					const me = String(this.userId || '');
					const idsPresent = new Set(merged.map(c => String(c?.id || '')));
					for (const [convId, entry] of Object.entries(map)) {
						if (!entry || String(entry.userId || '') !== me) continue;
						if (idsPresent.has(String(convId))) continue;
						const snap = entry.conversation || {};
						const msgs = Array.isArray(snap.messages) ? snap.messages : [];
						const lastMsg = msgs.length ? msgs[msgs.length - 1] : null;
						const lastTs = lastMsg?.timestamp ? new Date(lastMsg.timestamp).getTime() : (entry.leftAt ? new Date(entry.leftAt).getTime() : Date.now());
						merged.push({
							id: convId,
							name: snap.name || 'Group',
							isGroup: true,
							profilePhoto: snap.profilePhoto || snap.photo || null,
							lastMessage: lastMsg ? { timestamp: lastMsg.timestamp } : undefined,
							_snapshotLastTs: lastTs
						});
					}
				} catch {}

				this.conversations = merged;
				if (this.sortedConversations.length > 0 && !this.selectedConvId) {
					this.selectedConvId = this.sortedConversations[0].id;
				}
			} catch (e) {
				this.errormsg = e?.response?.data?.error || e.toString();
			} finally {
				if (showLoading) {
					this.loading = false;
				}
			}
		},
		newItem() {
			this.openSearchModal();
		},
		onConversationDeleted(payload) {
			const deletedId = String(payload?.deletedId || '');
			const nextFromChild = payload?.nextId ? String(payload.nextId) : '';
			this.conversations = (this.conversations || []).filter(c => {
				const cid = String(c?.id || c?.conversationId || c?.conversation_id || c?.ID || '');
				return cid && cid !== deletedId;
			});
			this.selectedConvId = null;
			this.$nextTick(async () => {
				await this.refresh();
				const fallback = this.sortedConversations[0];
				const nextId = nextFromChild || fallback?.id || fallback?.conversationId || fallback?.conversation_id || null;
				this.selectedConvId = nextId || null;
				if (nextId) {
					this.$router.push({ path: '/home', query: { conv: nextId } });
				} else {
					this.$router.push('/home');
				}
			});
		},
		async onGroupUpdated(payload) {
			await this.refresh();
			if (payload?.convId) {
				this.selectedConvId = payload.convId;
			}
		},
		selectConversation(convId) {
			if (this.forwardMode.active) {
				this.forwardToConversation(convId);
				return;
			}
			this.selectedConvId = convId;
		},
		async forwardToConversation(targetId) {
			if (!this.forwardMode.messageId || !this.forwardMode.fromConvId || !targetId) return;
			try {
				const token = localStorage.getItem('token');
				await this.$axios.post(
					`/conversations/${this.forwardMode.fromConvId}/messages/${this.forwardMode.messageId}/forward`,
					{ targetConversationId: targetId },
					token ? { headers: { Authorization: `Bearer ${token}` } } : {}
				);
				// open target conversation in the existing layout
				this.selectedConvId = targetId;
				this.exitForwardMode();
				// update route query to reflect selection
				this.$router.push({ path: '/home', query: { conv: targetId } });
			} catch (e) {
				this.errormsg = e?.response?.data?.error || 'Failed to forward message';
			}
		},
		exitForwardMode() {
			this.forwardMode = { active: false, fromConvId: '', messageId: '', search: '', suggestions: [], loading: false, timer: null };
			this.searchQuery = '';
		},
		onForwardSearchInput() {
			const q = (this.forwardMode.search || '').trim();
			if (this.forwardMode.timer) clearTimeout(this.forwardMode.timer);
			if (!q) { this.forwardMode.suggestions = []; this.forwardMode.loading = false; return; }
			this.forwardMode.loading = true;
			this.forwardMode.timer = setTimeout(async () => {
				try {
					const token = localStorage.getItem('token');
					const headers = token ? { Authorization: `Bearer ${token}` } : {};
					const res = await this.$axios.get(`/searchby?user=${encodeURIComponent(q)}`, { headers });
					const all = res?.data?.users || [];
					this.forwardMode.suggestions = all.filter(u => u && u.id && u.id !== this.userId).slice(0, 10);
				} catch { this.forwardMode.suggestions = []; }
				finally { this.forwardMode.loading = false; }
			}, 250);
		},
		async selectForwardUser(user) {
			if (!user || !this.forwardMode.messageId || !this.forwardMode.fromConvId) return;
			try {
				const token = localStorage.getItem('token');
				const headers = token ? { Authorization: `Bearer ${token}` } : {};
				const response = await this.$axios.post('/direct-conversations', { peerUserId: user.id }, { headers });
				const conv = response?.data || {};
				const targetId = conv.id || conv.ID || conv.conversationId || conv.conversation_id;
				if (!targetId) { this.errormsg = 'Failed to create conversation'; return; }
				await this.$axios.post(
					`/conversations/${this.forwardMode.fromConvId}/messages/${this.forwardMode.messageId}/forward`,
					{ targetConversationId: targetId },
					{ headers }
				);
				await this.refresh();
				if (!this.conversations.some(c => c && c.id === targetId)) {
					this.conversations.unshift({
						id: targetId,
						name: conv.name || user.username || 'Direct Chat',
						isGroup: false,
						profilePhoto: conv.profilePhoto || null
					});
				}
				this.selectedConvId = targetId;
				this.exitForwardMode();
				this.$router.push({ path: '/home', query: { conv: targetId } });
			} catch (e) {
				this.errormsg = e?.response?.data?.error || 'Failed to forward message';
			}
		},
		getConvPhoto(conv) {
			if (!conv) return this.letterAvatar('');
			const photo = conv.profilePhoto || conv.photo || '';
			if (typeof photo === 'string') {
				if (photo.startsWith('data:')) return photo;
				if (photo.trim()) return `data:image/png;base64,${photo}`;
			}
			const name = conv.name || 'Group';
			return this.letterAvatar(name);
		},
		getLastMessagePreview(conv) {
			try {
				const lm = conv?.lastMessage || conv?.LastMessage || {};
				const contentType = lm?.content?.type || lm?.Content?.Type || '';
				const contentValue = lm?.content?.value || lm?.Content?.Value || '';
				
				if (contentType.toLowerCase() === 'image') {
					return '📷 Photo';
				}
				
				if (contentValue) {
					try {
						const decoded = atob(contentValue);
						return decoded.length > 50 ? decoded.substring(0, 50) + '...' : decoded;
					} catch {
						return contentValue.length > 50 ? contentValue.substring(0, 50) + '...' : contentValue;
					}
				}
				
				return 'No messages yet';
			} catch {
				return 'No messages yet';
			}
		},
		getLastMessageTime(conv) {
			try {
				const lm = conv?.lastMessage || conv?.LastMessage || {};
				const timestamp = lm?.timestamp || lm?.Timestamp || lm?.createdAt || lm?.CreatedAt || '';
				if (!timestamp) return '';
				
				const date = new Date(timestamp);
				if (isNaN(date.getTime())) return '';
				
				const now = new Date();
				const diff = now - date;
				
				const isToday = date.getDate() === now.getDate() && 
								date.getMonth() === now.getMonth() && 
								date.getFullYear() === now.getFullYear();
				
				const isYesterday = () => {
					const yesterday = new Date(now);
					yesterday.setDate(yesterday.getDate() - 1);
					return date.getDate() === yesterday.getDate() && 
						   date.getMonth() === yesterday.getMonth() && 
						   date.getFullYear() === yesterday.getFullYear();
				};
				
				if (isToday) {
					return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit', hour12: false });
				} else if (isYesterday()) {
					return 'Yesterday';
				} else if (diff < 7 * 24 * 60 * 60 * 1000) {
					return date.toLocaleDateString('en-US', { weekday: 'short' });
				} else {
					return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
				}
			} catch {
				return '';
			}
		},
		openSearchModal() {
			this.searchModalOpen = true;
		},
		closeSearchModal() {
			this.searchModalOpen = false;
		},
		async onChatStarted(convId) {
			this.searchModalOpen = false;
			try {
				await this.refresh();
			} catch (e) {}
			this.selectedConvId = convId;
			this.$router.push({ path: '/home', query: { conv: convId } });
		},
	},
	mounted() {
		this.refresh();
		if (this.$route.query.conv) {
			this.selectedConvId = this.$route.query.conv;
		}
		if (this.$route.query.forward && this.$route.query.from) {
			this.forwardMode.active = true;
			this.forwardMode.messageId = String(this.$route.query.forward);
			this.forwardMode.fromConvId = String(this.$route.query.from);
		}
		this.pollingInterval = setInterval(() => {
			this.refresh(false);
		}, 500);
	},
	beforeUnmount() {
		if (this.pollingInterval) {
			clearInterval(this.pollingInterval);
		}
	},
	watch: {
		'$route.query.conv'(newId) {
			if (newId) {
				this.selectedConvId = newId;
			}
		},
		'$route.query.forward'(msgId) {
			if (msgId && this.$route.query.from) {
				this.forwardMode.active = true;
				this.forwardMode.messageId = String(msgId);
				this.forwardMode.fromConvId = String(this.$route.query.from);
			}
		}
	}
};
</script>

<template>
	<div class="home-container">
		<div class="home-header">
			<h1>Chats</h1>
			<div class="btn-group">
				<button type="button" class="btn-primary" @click="openSearchModal">
					New chat
				</button>
				<button type="button" class="btn-refresh" @click="refresh" title="Refresh">
					Refresh
				</button>
			</div>
		</div>

		<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>

		<div v-if="!loading && hasConversations" class="chat-layout">
			<aside class="conversations-sidebar">
				<div v-if="forwardMode.active" class="forward-inline">
					<input
						v-model="forwardMode.search"
						class="input"
						placeholder="Search users to forward..."
						@input="onForwardSearchInput"
					/>
					<div v-if="forwardMode.loading" class="hint muted">Searching…</div>
					<div v-if="forwardMode.suggestions.length" class="forward-suggestions">
						<div class="forward-item" v-for="u in forwardMode.suggestions" :key="u.id" @click="selectForwardUser(u)">
							<div class="item-name">{{ u.username }}</div>
						</div>
					</div>
					<div class="hint muted small">Tap a chat below to forward</div>
				</div>
				<div v-else class="default-search">
					<input
						v-model="searchQuery"
						class="input"
						placeholder="Search chats..."
					/>
				</div>
				<div
					v-for="conv in filteredSortedConversations"
					:key="conv.id"
					class="conv-item"
					:class="{ active: selectedConvId === conv.id }"
					@click="selectConversation(conv.id)"
				>
					<div class="conv-avatar">
						<img :src="getConvPhoto(conv)" :alt="conv.name || 'Chat'" />
					</div>
					<div class="conv-info">
						<div class="conv-header">
							<div class="conv-name">{{ conv.name || 'Unnamed Chat' }}</div>
							<div class="conv-time">{{ getLastMessageTime(conv) }}</div>
						</div>
						<div class="conv-preview">{{ getLastMessagePreview(conv) }}</div>
					</div>
				</div>
			</aside>

			<!-- Right side: Chat view -->
			<main class="chat-main">
				<div v-if="selectedConvId" class="chat-shell">
							<ConvView
								:key="selectedConvId"
								:conversationId="selectedConvId"
								:embedded="true"
								@conversation-deleted="onConversationDeleted"
								@group-updated="onGroupUpdated"
							/>
				</div>
				<div v-else class="no-selection">
					Select a conversation to start chatting
				</div>
			</main>
		</div>

		<!-- Empty state -->
		<div v-else-if="!loading && !hasConversations" class="empty-state">
			Ops, seems like you still have no active chats yet.
			<button class="btn-primary mt-3" @click="newItem">Start a New Chat</button>
		</div>

		<!-- Search modal -->
		<div v-if="searchModalOpen" class="modal-overlay" @click.self="closeSearchModal">
			<div class="modal-card search-modal">
				<div class="modal-header">
					<h2>Search</h2>
					<button class="close-btn" @click="closeSearchModal" aria-label="Close search">×</button>
				</div>
				<div class="modal-body">
					<SearchView @chat-started="onChatStarted" />
				</div>
			</div>
		</div>
	</div>
</template>

<style scoped>
.home-container {
	height: 88vh;
	display: flex;
	flex-direction: column;
	background: var(--bg);
	color: var(--text);
	border-radius: 12px;
	overflow: hidden;
	margin-top: .75rem;
}

.home-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	padding: 1rem 1.5rem;
	border-bottom: 1px solid var(--border);
	background: var(--bg-alt);
	border-radius: var(--radius) var(--radius) 0 0;
}

.home-header h1 {
	margin: 0;
	font-size: 1.5rem;
	font-weight: 700;
}

.btn-group {
	display: flex;
	gap: 0.5rem;
	align-items: center;
}

.btn-icon {
	padding: 0.5rem;
	background: transparent;
	border: 1px solid var(--border);
	color: var(--text);
	cursor: pointer;
	font-size: 1.2rem;
}

.btn-icon:hover {
	background: var(--bg-hover);
}

.btn-primary {
	padding: 0.5rem 1rem;
	background: var(--accent);
	color: #000;
	border: none;
	border-radius: var(--radius);
	font-weight: 700;
	cursor: pointer;
}

.btn-primary:hover {
	opacity: 0.9;
}

.btn-refresh {
	padding: 0.5rem 1rem;
	background: var(--bg-alt);
	color: var(--accent);
	border: 1px solid var(--accent);
	border-radius: var(--radius);
	font-weight: 700;
	cursor: pointer;
}
.btn-refresh:hover {
	background: color-mix(in oklab, var(--bg-alt) 70%, var(--accent) 30%);
	box-shadow: 0 0 8px rgba(0,229,255,0.25);
}

.chat-layout {
	display: grid;
	grid-template-columns: 320px 1fr;
	flex: 1;
	overflow: hidden;
}

.conversations-sidebar {
	border-right: 1px solid var(--border);
	overflow-y: auto;
	background: var(--bg-alt);
	border-bottom-left-radius: var(--radius);
}

.default-search { padding: .75rem 1rem; border-bottom: 1px solid var(--border); background: var(--bg-alt); }
.default-search .input { width: 100%; padding: .5rem; border: 1px solid var(--border); border-radius: var(--radius); background: var(--bg); color: var(--text); }

.forward-inline { padding: .75rem 1rem; border-bottom: 1px solid var(--border); background: var(--bg-alt); }
.forward-inline .input { width: 100%; padding: .5rem; border: 1px solid var(--border); border-radius: var(--radius); background: var(--bg); color: var(--text); }
.forward-suggestions { background: var(--bg); border: 1px solid var(--border); border-radius: 8px; margin-top: .35rem; max-height: 220px; overflow-y: auto; }
.forward-item { padding: .5rem .75rem; border-bottom: 1px solid var(--border); cursor: pointer; }
.forward-item:last-child { border-bottom: none; }
.forward-item:hover { background: var(--bg-hover); }
.hint.small { font-size: .75rem; }

.conv-item {
	display: flex;
	align-items: center;
	gap: 1rem;
	padding: 1rem 1.5rem;
	cursor: pointer;
	border-bottom: 1px solid var(--border);
	transition: background 0.2s;
}

.conv-item:hover {
	background: var(--bg-hover);
}

.conv-item.active {
	background: var(--bg-hover);
	border-left: 3px solid var(--accent);
}

.conv-avatar {
	width: 48px;
	height: 48px;
	border-radius: 50%;
	display: grid;
	place-items: center;
	overflow: hidden;
	flex-shrink: 0;
	background: var(--bg);
}

.conv-avatar img {
	width: 100%;
	height: 100%;
	object-fit: cover;
	object-position: center;
	display: block;
}

.conv-info {
	flex: 1;
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 0.25rem;
}

.conv-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: 0.5rem;
}

.conv-name {
	font-weight: 600;
	font-size: 1rem;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
	flex: 1;
	min-width: 0;
}

.conv-time {
	font-size: 0.75rem;
	color: var(--text-dim);
	flex-shrink: 0;
	white-space: nowrap;
}

.conv-preview {
	font-size: 0.875rem;
	color: var(--text-dim);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.chat-main {
	overflow: hidden;
	display: flex;
	flex-direction: column;
}

.chat-shell {
	width: 100%;
	height: 100%;
	display: grid;
	grid-template-rows: 1fr;
	background: var(--bg);
	overflow: hidden;
}

.chat-shell > * { height: 100%; width: 100%; }

.no-selection {
	display: flex;
	align-items: center;
	justify-content: center;
	height: 100%;
	color: var(--text-dim);
	font-size: 1.25rem;
}

.empty-state {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	height: 100%;
	color: var(--text);
	font-size: 1.5rem;
	font-weight: 700;
	padding: 2rem;
	text-align: center;
}

.mt-3 {
	margin-top: 1rem;
}

.rounded {
	border-radius: var(--radius);
}

.modal-overlay {
	position: fixed;
	inset: 0;
	background: rgba(0,0,0,.65);
	display: grid;
	place-items: center;
	z-index: 3000;
	backdrop-filter: blur(4px);
}

.modal-card {
	width: min(96vw, 500px);
	max-height: 90vh;
	overflow-y: auto;
	border-radius: 16px;
	box-shadow: 0 20px 60px rgba(0,0,0,.45);
	background: var(--bg);
	border: 1px solid var(--border);
}

.search-modal .modal-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: .75rem 1rem;
	border-bottom: 1px solid var(--border);
}

.search-modal .modal-body {
	padding: 1rem;
}

.close-btn {
	background: transparent;
	border: none;
	color: var(--text);
	font-size: 1.25rem;
	cursor: pointer;
	padding: .25rem .5rem;
}
.close-btn:hover { color: var(--accent); }
</style>
