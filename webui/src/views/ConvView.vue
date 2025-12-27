<template>
  <section class="conversation">
    <header class="conv-header">
      <router-link v-if="!embedded" to="/home" class="back">← Back</router-link>
      <div class="peer">
        <img 
          v-if="conversationPhoto" 
          :src="conversationPhoto" 
          class="avatar" 
          :alt="(conversation.name || 'Chat') + ' photo'"
          @click="openUserProfileModal"
          style="cursor: pointer;"
        />
        <div class="meta">
          <h2 
            class="name"
            @click="openUserProfileModal"
            style="cursor: pointer;"
          >{{ conversation.name || 'Conversation' }}</h2>
          <div class="muted" v-if="conversation.membersIds?.length">
            {{ conversation.membersIds.length }} member(s)
          </div>
          <div v-if="isGroupChat" class="actions">
            <button type="button" class="link" @click="openParticipants">Participants</button>
            <button type="button" class="link" :disabled="!isMember" @click="editGroup">Edit Group</button>
          </div>
        </div>
      </div>
      <div class="header-actions">
        <template v-if="isGroupChat">
          <button v-if="!hasLeftGroup" type="button" class="btn danger" :disabled="!isMember" @click="leaveGroup">Leave Group</button>
          <button v-else type="button" class="btn danger" @click="deleteGroup">Delete Group</button>
        </template>
        <template v-else>
          <button type="button" class="btn danger" @click="deleteConversation">Delete Chat</button>
        </template>
      </div>
    </header>

    <div ref="scrollArea" class="messages">
      <LoadingSpinner :loading="loading">
        <ErrorMsg v-if="errorMessage" :msg="errorMessage" />
        <div v-if="toast.show" class="toast">{{ toast.msg }}
          <button v-if="toast.targetId" class="link" @click="openToastTarget">Open chat</button>
        </div>

        <template v-for="(item, idx) in groupedMessages" :key="item.type === 'date' ? 'date-' + idx : (item.type === 'creationNotice' ? 'crt-' + idx : (item.type === 'leaveNotice' ? 'lv-' + idx : (item.type === 'memberAdded' ? 'ma-' + idx : (item.type === 'messageCombined' ? 'cmb-' + (item.primary?.id || idx) : item.value.id))))">
          <div v-if="item.type === 'date'" class="date-separator">
            <div class="date-badge">{{ formatDate(item.timestamp) }}</div>
          </div>
          <div v-else-if="item.type === 'creationNotice'" class="date-separator">
            <div class="date-badge">{{ creatorName }} created this group</div>
          </div>
          <div v-else-if="item.type === 'leaveNotice'" class="date-separator">
            <div class="date-badge">{{ item.username }} left the group chat</div>
          </div>
          <div v-else-if="item.type === 'memberAdded'" class="date-separator">
            <div class="date-badge">{{ item.message }}</div>
          </div>
          <div
            v-else-if="item.type === 'message'"
            class="msg-row"
            :class="{ own: isOwn(item.value) }"
          >
            <div class="bubble">
            <div class="sender-name">{{ isOwn(item.value) ? 'You' : (item.value.sender?.username || 'Unknown') }}</div>
            <div v-if="item.value.forwarded_from" class="fwd">
              <svg class="fwd-icon" viewBox="0 0 16 16" fill="none">
                <path d="M1 8h10M8 4l4 4-4 4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
              Forwarded
            </div>

            <div v-if="getReplyInfo(item.value)" class="reply-container">
              <div class="reply-to-username">{{ getReplyInfo(item.value).username }}</div>
              <div class="reply-to-message">{{ getReplyInfo(item.value).preview }}</div>
            </div>

            <div v-if="isImageMessage(item.value)" class="attachment">
              <img :src="imageSrc(item.value)" alt="Image attachment" />
            </div>
            <div v-else-if="getActualMessageText(item.value)" class="text" v-text="getActualMessageText(item.value)"></div>

            <div class="meta-line">
              <span class="time">{{ formatTime(item.value.timestamp) }}</span>
              <span class="status" v-if="isOwn(item.value) && item.value.message_status" :class="statusClass(item.value.message_status)" :title="item.value.message_status">{{ statusIcon(item.value.message_status) }}</span>
            </div>

            <div class="actions">
              <button type="button" class="link" @click.stop.prevent="openReply(item.value)">Reply</button>
              <button type="button" class="link" @click.stop.prevent="openForward(item.value.id)">Forward</button>
              <button v-if="myReaction(item.value)" type="button" class="link" @click.stop.prevent="removeMyReaction(item.value)">Remove Reaction</button>
              <button v-if="isOwn(item.value)" type="button" class="link danger" @click.stop.prevent="del(item.value.id)">Delete</button>
            </div>
            <div
              class="reaction-trigger"
              :class="{ left: isOwn(item.value), right: !isOwn(item.value), open: reactionPicker.openFor === item.value.id }"
              @click.stop.prevent="togglePicker(item.value.id)"
              title="Add reaction"
            >
              +
            </div>
            <div v-if="reactionPicker.openFor === item.value.id" class="reaction-picker" :class="{ left: isOwn(item.value), right: !isOwn(item.value) }">
              <button class="rx" :class="{ active: myReaction(item.value) === 'like' }" @click.stop.prevent="react(item.value.id, 'like')">{{ reactionEmoji('like') }}</button>
              <button class="rx" :class="{ active: myReaction(item.value) === 'heart' }" @click.stop.prevent="react(item.value.id, 'heart')">{{ reactionEmoji('heart') }}</button>
              <button class="rx" :class="{ active: myReaction(item.value) === 'laugh' }" @click.stop.prevent="react(item.value.id, 'laugh')">{{ reactionEmoji('laugh') }}</button>
              <button class="rx" :class="{ active: myReaction(item.value) === 'sad_face' }" @click.stop.prevent="react(item.value.id, 'sad_face')">{{ reactionEmoji('sad_face') }}</button>
              <button class="rx" :class="{ active: myReaction(item.value) === 'angry_face' }" @click.stop.prevent="react(item.value.id, 'angry_face')">{{ reactionEmoji('angry_face') }}</button>
            </div>
            <div v-if="getTotalReactionCount(item.value) > 0" class="reactions-container">
              <div
                v-for="(group, gIdx) in getGroupedReactions(item.value)"
                :key="'g-' + gIdx"
                class="reaction-group-wrapper"
              >
                <span
                  class="reaction-group"
                  :class="{ mine: group.mine }"
                >
                  {{ reactionEmoji(group.type) }}
                </span>
                <div class="reaction-tooltip">
                  <div class="tooltip-label">Reacted:</div>
                  <div class="tooltip-usernames">{{ group.usernames.join(', ') }}</div>
                </div>
              </div>
              <span class="reaction-count">{{ getTotalReactionCount(item.value) }}</span>
            </div>
          </div>
        </div>
          <div v-else-if="item.type === 'messageCombined'" class="msg-row" :class="{ own: isOwn(item.primary) }">
            <div class="bubble">
              <div class="sender-name">{{ isOwn(item.primary) ? 'You' : (item.primary?.sender?.username || 'Unknown') }}</div>
              <div v-if="item.primary?.forwarded_from" class="fwd">
                <svg class="fwd-icon" viewBox="0 0 16 16" fill="none">
                  <path d="M1 8h10M8 4l4 4-4 4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
                </svg>
                Forwarded
              </div>

              <div class="reply-container">
                <div class="reply-to-username">{{ item.reply.username }}</div>
                <div class="reply-to-message">{{ item.reply.preview }}</div>
              </div>

              <div v-if="isImageMessage(item.primary)" class="attachment">
                <img :src="imageSrc(item.primary)" alt="Image attachment" />
              </div>

              <div class="meta-line">
                <span class="time">{{ formatTime(item.primary.timestamp) }}</span>
                <span class="status" v-if="isOwn(item.primary) && item.primary.message_status" :class="statusClass(item.primary.message_status)" :title="item.primary.message_status">{{ statusIcon(item.primary.message_status) }}</span>
              </div>

              <div class="actions">
                <button type="button" class="link" @click.stop.prevent="openReply(item.primary)">Reply</button>
                <button type="button" class="link" @click.stop.prevent="openForward(item.primary.id)">Forward</button>
                <button v-if="myReaction(item.primary)" type="button" class="link" @click.stop.prevent="removeMyReaction(item.primary)">Remove Reaction</button>
                <button v-if="isOwn(item.primary)" type="button" class="link danger" @click.stop.prevent="del(item.primary.id)">Delete</button>
              </div>
              <div
                class="reaction-trigger"
                :class="{ left: isOwn(item.primary), right: !isOwn(item.primary), open: reactionPicker.openFor === item.primary.id }"
                @click.stop.prevent="togglePicker(item.primary.id)"
                title="Add reaction"
              >
                +
              </div>
              <div v-if="reactionPicker.openFor === item.primary.id" class="reaction-picker" :class="{ left: isOwn(item.primary), right: !isOwn(item.primary) }">
                <button class="rx" :class="{ active: myReaction(item.primary) === 'like' }" @click.stop.prevent="react(item.primary.id, 'like')">{{ reactionEmoji('like') }}</button>
                <button class="rx" :class="{ active: myReaction(item.primary) === 'heart' }" @click.stop.prevent="react(item.primary.id, 'heart')">{{ reactionEmoji('heart') }}</button>
                <button class="rx" :class="{ active: myReaction(item.primary) === 'laugh' }" @click.stop.prevent="react(item.primary.id, 'laugh')">{{ reactionEmoji('laugh') }}</button>
                <button class="rx" :class="{ active: myReaction(item.primary) === 'sad_face' }" @click.stop.prevent="react(item.primary.id, 'sad_face')">{{ reactionEmoji('sad_face') }}</button>
                <button class="rx" :class="{ active: myReaction(item.primary) === 'angry_face' }" @click.stop.prevent="react(item.primary.id, 'angry_face')">{{ reactionEmoji('angry_face') }}</button>
              </div>
              <div v-if="getTotalReactionCount(item.primary) > 0" class="reactions-container">
                <div
                  v-for="(group, gIdx) in getGroupedReactions(item.primary)"
                  :key="'g-' + gIdx"
                  class="reaction-group-wrapper"
                >
                  <span
                    class="reaction-group"
                    :class="{ mine: group.mine }"
                  >
                    {{ reactionEmoji(group.type) }}
                  </span>
                  <div class="reaction-tooltip">
                    <div class="tooltip-label">Reacted:</div>
                    <div class="tooltip-usernames">{{ group.usernames.join(', ') }}</div>
                  </div>
                </div>
                <span class="reaction-count">{{ getTotalReactionCount(item.primary) }}</span>
              </div>
            </div>
          </div>
        </template>
      </LoadingSpinner>
    </div>

    <footer class="composer">
      <div v-if="reply.active" class="reply-banner">
        <div class="reply-content">
          <div class="reply-username">{{ reply.username || 'User' }}</div>
          <div class="reply-message">{{ reply.preview }}</div>
        </div>
        <button class="reply-close" @click="cancelReply">✕</button>
      </div>
      <div class="input-row">
      <input
        v-model="newMessage"
        class="input"
        type="text"
        placeholder="Type your message..."
        @keyup.enter="send"
        ref="messageInput"
      />
      <input
        ref="fileInput"
        class="file-input"
        type="file"
        accept="image/*"
        @click="resetFileInput"
        @change="attachPhoto"
        aria-label="Attach image"
        :disabled="!isMember"
      />
      <button
        type="button"
        class="attach-btn"
        title="Allega immagine"
        @click="openFilePicker"
        aria-label="Apri selettore immagini"
        :disabled="!isMember"
      >
        <svg class="attach-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
          <rect x="4" y="5" width="16" height="14" rx="3" ry="3" />
          <path d="M8.5 13.5 11 16l3.5-4.5 4 5" />
          <circle cx="10" cy="9" r="1.5" />
        </svg>
      </button>
      <button class="btn" :disabled="!canSend || sending" @click="send">{{ sending ? 'Sending…' : 'Send' }}</button>
      </div>
    </footer>

    <div v-if="forward.open" class="forward-overlay" @click.self="closeForward">
      <div class="forward-card">
        <h3>Forward message to</h3>
        <div class="forward-search">
          <input 
            v-model="forward.newUsername" 
            class="input" 
            placeholder="Search for users..." 
            @input="onForwardUserInput"
            ref="forwardSearchInput"
          />
          <div v-if="forward.suggestLoading" class="hint muted">Searching…</div>
          <div v-else-if="forward.newUsername && !forward.suggestions.length" class="hint muted">No users found</div>
          <div v-if="forward.suggestions && forward.suggestions.length" class="forward-suggestions">
            <div class="forward-item" v-for="u in forward.suggestions" :key="u.id" @click="selectForwardUser(u)">
              <div class="item-name">{{ u.username }}</div>
            </div>
          </div>
        </div>
        
        <div v-if="allConversations && allConversations.length" class="recent-chats">
          <h4>Recent chats</h4>
          <div class="forward-item" v-for="c in allConversations" :key="c.conversationId" @click="forwardToConversation(c.conversationId)">
            <div class="item-name">{{ c.displayName }}</div>
          </div>
        </div>

        <div class="forward-actions">
          <button class="btn secondary" @click="closeForward">Cancel</button>
        </div>
      </div>
    </div>

    <div v-if="deleteDialog.open" class="delete-overlay" @click.self="cancelDelete">
      <div class="delete-card">
        <h3>Delete Message</h3>
        <p>Are you sure you want to delete this message? This action cannot be undone.</p>
        <div class="delete-actions">
          <button class="btn danger" @click="confirmDelete">Delete</button>
          <button class="btn secondary" @click="cancelDelete">Cancel</button>
        </div>
      </div>
    </div>

    <div v-if="participantsModal.open" class="forward-overlay" @click.self="closeParticipants">
      <div class="forward-card">
        <h3>Group participants</h3>
        <div v-if="participantsList.length === 0" class="hint muted">No participants found</div>
        <div v-else class="participants-list">
          <div class="participant-item" v-for="participant in participantsList" :key="participant.id">
            <div class="participant-avatar">
              <img :src="getParticipantPhoto(participant)" :alt="participant.username" />
            </div>
            <div class="participant-name">{{ participant.username }}</div>
          </div>
        </div>
        <div class="forward-actions">
          <button class="btn secondary" @click="closeParticipants">Close</button>
        </div>
      </div>
    </div>

    <div v-if="leaveGroupDialog.open" class="forward-overlay" @click.self="cancelLeaveGroup">
      <div class="delete-card">
        <h3>Leave Group</h3>
        <p>Are you sure you want to leave this group? You won't be able to send or receive messages from this group anymore.</p>
        <div class="delete-actions">
          <button class="btn danger" @click="confirmLeaveGroup">Leave Group</button>
          <button class="btn secondary" @click="cancelLeaveGroup">Cancel</button>
        </div>
      </div>
    </div>

    <div v-if="deleteGroupDialog.open" class="forward-overlay" @click.self="cancelDeleteGroup">
      <div class="delete-card">
        <h3>Delete Group</h3>
        <p>Are you sure you want to delete this group from your chat list? This action cannot be undone.</p>
        <div class="delete-actions">
          <button class="btn danger" @click="confirmDeleteGroup">Delete Group</button>
          <button class="btn secondary" @click="cancelDeleteGroup">Cancel</button>
        </div>
      </div>
    </div>
    
      <div v-if="deleteConversationDialog.open" class="delete-overlay" @click.self="cancelDeleteConversation">
        <div class="delete-card">
          <h3>Delete Chat</h3>
          <p>Are you sure you want to delete this chat from your list? This action cannot be undone.</p>
          <div class="delete-actions">
            <button class="btn danger" @click="confirmDeleteConversation">Delete Chat</button>
            <button class="btn secondary" @click="cancelDeleteConversation">Cancel</button>
          </div>
        </div>
      </div>

      <div v-if="userProfileModal.open" class="profile-overlay" @click.self="closeUserProfileModal">
        <div class="profile-modal-card">
          <button class="close-btn" @click="closeUserProfileModal">×</button>
          <div class="profile-content">
            <img 
              v-if="userProfileModal.photo" 
              :src="userProfileModal.photo" 
              alt="Profile photo" 
              class="profile-photo"
            />
            <div v-else class="profile-photo-default">{{ userProfileModal.username?.charAt(0).toUpperCase() || '?' }}</div>
            <h3 class="profile-username">@{{ userProfileModal.username }}</h3>
            <p class="profile-description">{{ userProfileModal.description || 'Hey, I\'m using Echo!' }}</p>
          </div>
        </div>
      </div>
  </section>
  <div v-if="groupEditOpen" class="modal-overlay" @click.self="closeGroupEdit">
    <div class="modal-card">
      <GroupEditView :group-id-prop="effectiveConversationId" :embedded="true" @close="closeGroupEdit" />
    </div>
  </div>
</template>

<script>
import GroupEditView from './GroupEditView.vue';

export default {
    name: "ConvView",
  components: { GroupEditView },
    props: {
        conversationId: {
            type: String,
            default: null
        },
        embedded: {
            type: Boolean,
            default: false
        }
    },
    data() {
        return {
            loading: true,
            sending: false,
            forwarding: false,
            errorMessage: null,
            newMessage: '',
            photoAttachB64: '',
            toast: { show: false, msg: "", targetId: '' },
            reply: { active: false, preview: '', username: '' },
            deleteDialog: { open: false, messageId: null, pairedId: null },
        reactionPicker: { openFor: '' },
        tempMyReaction: {},
            conversation: {
                id: null,
                displayName: '',
                photo: null,
                membersIds: [],
                messages: []
            },
          participantsModal: { open: false },
          leaveGroupDialog: { open: false },
          deleteGroupDialog: { open: false },
          deleteConversationDialog: { open: false },
            hasLeftGroup: false,
            allConversations: [],
            forward: { open: false, messageId: null, target: '', newUsername: '', suggestions: [], suggestTimer: null, suggestLoading: false, selectedUserId: '' },
            pollId: null,   
            userId: localStorage.getItem('userId') || null,
            reactBusy: {},
            groupEditOpen: false,
            userProfileModal: { open: false, username: '', photo: null, description: '' },
        };
    },
    computed: {
      isMember() {
        if (!this.isGroupChat) return true;
        const me = String(this.userId || '');
        const ids = (this.conversation?.membersIds || []).map(x => String(x || ''));
        const partIds = (this.conversation?.participants || []).map(p => String((p && (p.id || p.userId)) || ''));
        const arraysPopulated = (ids.length > 0) || (partIds.length > 0);
        const inGroup = arraysPopulated ? (ids.includes(me) || partIds.includes(me)) : true;
        return inGroup && !this.hasLeftGroup;
      },
        effectiveConversationId() {
            return this.conversationId || this.$route.params.conversationId;
        },
    conversationPhoto() {
        const b64 = this.conversation?.profilePhoto || this.conversation?.photo;
        if (b64) return 'data:image/png;base64,' + b64;
        const name = this.conversation?.name || this.conversation?.displayName || 'Group';
        return this.makeLetterAvatar(name);
      },
        canSend() {
            if (this.isGroupChat && !this.isMember) return false;
            return (this.newMessage && this.newMessage.trim().length > 0) || !!this.photoAttachB64;
        },
        canForwardNew() {
            const v = (this.forward?.newUsername || '').trim();
            const okLen = v.length >= 3 && v.length <= 16;
            const okChars = /^[A-Za-z0-9_]+$/.test(v);
            return okLen && okChars;
        },
        groupedMessages() {
            const messages = this.conversation?.messages || [];
            const groups = [];
            let lastDate = null;
            const creationTs = this.getCreationTimestamp();
            const creationDay = creationTs ? this.getMessageDate(creationTs) : null;
            let creationInserted = false;

            if (messages.length === 0 && this.isGroupChat && creationDay) {
              groups.push({ type: 'date', value: creationDay, timestamp: creationTs });
              groups.push({ type: 'creationNotice' });
              return groups;
            }

            for (let i = 0; i < messages.length; i++) {
              const msg = messages[i];
              const msgDate = this.getMessageDate(msg.timestamp);
              if (msgDate !== lastDate) {
                groups.push({ type: 'date', value: msgDate, timestamp: msg.timestamp });
                if (this.isGroupChat && creationDay && msgDate === creationDay && !creationInserted) {
                  groups.push({ type: 'creationNotice' });
                  creationInserted = true;
                }
                lastDate = msgDate;
              }

              if (msg.type === 'system' && msg.systemType === 'leave') {
                groups.push({ type: 'leaveNotice', username: msg.username });
                continue;
              }
              const actualText = this.getActualMessageText(msg) || '';
              if (this.isGroupChat && typeof actualText === 'string' && actualText.endsWith('left the group chat')) {
                const uname = actualText.replace(' left the group chat', '').trim();
                if (uname) {
                  groups.push({ type: 'leaveNotice', username: uname });
                  continue;
                }
              }

              const contentType = msg?.content?.type || '';
              const contentValue = msg?.content?.value || '';
              if (contentType === 'system' && contentValue.startsWith('system:member_added:')) {
                const parts = contentValue.split(':');
                if (parts.length >= 6) {
                  const adderID = parts[2];
                  const adderUsername = parts[3];
                  const addedUserID = parts[4];
                  const addedUsername = parts[5];
                  const message = this.formatMemberAddedMessage(adderID, adderUsername, addedUserID, addedUsername);
                  groups.push({ type: 'memberAdded', message });
                  continue;
                }
              }

              const replyInfo = this.getReplyInfo(msg);
              const isReplyOnly = !!replyInfo && (!replyInfo.actualMessage || replyInfo.actualMessage.length === 0) && (String(msg?.content?.type || 'text').toLowerCase() === 'text');
              const next = messages[i + 1];
              if (isReplyOnly && next && (next?.sender?.id || next?.senderId) === (msg?.sender?.id || msg?.senderId) && this.isImageMessage(next) && this.isNearSameDay(msg.timestamp, next.timestamp)) {
                groups.push({ type: 'messageCombined', reply: replyInfo, primary: next });
                i += 1;
                continue;
              }

              groups.push({ type: 'message', value: msg });
            }
            return groups;
        },
        creatorName() {
          const cid = this.creatorId();
          if (!cid) return 'User';
          const name = this.getUsernameById(cid);
          return name || 'User';
        },
        isGroupChat() {
            return this.conversation?.isGroup === true || (this.conversation?.membersIds?.length || 0) > 2;
        },
        participantsList() {
          const participants = this.conversation?.participants || [];
          console.log('Participants from backend:', participants);
          
          if (this.hasLeftGroup) {
            return participants.filter(p => {
              const pId = String(p?.id || p?.ID || '');
              const uId = String(this.userId || '');
              return pId !== uId;
            });
          }
          
          return participants;
        },
    },

methods: {
        creatorId() {
          try {
            const cid = this.conversation?.createdBy || this.conversation?.creatorId || null;
            return cid;
          } catch { return null; }
        },
        formatMemberAddedMessage(adderID, adderUsername, addedUserID, addedUsername) {
          const currentUserId = String(this.userId || '');
          
          if (String(adderID) === currentUserId) {
            return `You added ${addedUsername} to the group chat`;
          }
          
          if (String(addedUserID) === currentUserId) {
            return `You have been added in this group by ${adderUsername}`;
          }
          
          return `${adderUsername} added ${addedUsername} to the group chat`;
        },
        openParticipants() {
          this.participantsModal.open = true;
        },
        editGroup() {
          if (!this.isGroupChat) return;
          if (!this.isMember) { this.showToast('You are no longer in this group'); return; }
          const id = this.effectiveConversationId;
          if (!id) return;
          this.groupEditOpen = true;
        },
        closeParticipants() {
          this.participantsModal.open = false;
        },
        getParticipantPhoto(participant) {
          if (!participant) return this.makeLetterAvatar('');
          const photo = participant.photo || participant.Photo;
          if (typeof photo === 'string' && photo.length > 0) {
            if (photo.startsWith('data:')) return photo;
            if (photo.trim()) return `data:image/png;base64,${photo}`;
          }
          const name = participant.username || participant.name || '';
          return this.makeLetterAvatar(name);
        },
        async leaveGroup() {
          this.leaveGroupDialog.open = true;
        },
        cancelLeaveGroup() {
          this.leaveGroupDialog.open = false;
        },
        deleteGroup() {
          this.deleteGroupDialog.open = true;
        },
        deleteConversation() {
          this.deleteConversationDialog.open = true;
        },
        cancelDeleteGroup() {
          this.deleteGroupDialog.open = false;
        },
        cancelDeleteConversation() {
          this.deleteConversationDialog.open = false;
        },
        async confirmDeleteGroup() {
          this.deleteGroupDialog.open = false;
          
          try {

            const raw = localStorage.getItem('leftConversations') || '{}';
            let leftMap = {};
            try { leftMap = JSON.parse(raw) || {}; } catch { leftMap = {}; }
            
            const deletedGroupId = this.effectiveConversationId;
            
            delete leftMap[deletedGroupId];
            localStorage.setItem('leftConversations', JSON.stringify(leftMap));
            
            this.showToast('Group deleted from your chats');
            
            await this.loadConversationsList();
            
            const deletedIdStr = String(deletedGroupId || '');
            const availableConversations = (this.allConversations || []).filter(conv => {
              const cid = String(conv?.id || conv?.conversationId || conv?.conversation_id || conv?.ID || '');
              return cid && cid !== deletedIdStr;
            });

            const pickNextConversationId = (list) => {
              if (!Array.isArray(list) || list.length === 0) return null;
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
              const sorted = [...list].sort((a, b) => tsOf(b) - tsOf(a));
              const top = sorted[0] || {};
              return top.id || top.conversationId || top.conversation_id || top.ID || null;
            };

            const nextConversationId = pickNextConversationId(availableConversations);

            if (this.embedded) {
              this.$emit('conversation-deleted', { deletedId: deletedGroupId, nextId: nextConversationId });
              if (nextConversationId) {
                this.$router.push({ path: '/home', query: { conv: nextConversationId } });
              } else {
                this.$router.push('/home');
              }
              return;
            }

            if (nextConversationId) {
              this.$router.push({ path: '/home', query: { conv: nextConversationId } });
            } else {
              this.$router.push('/home');
            }
          } catch (e) {
            console.error('Failed to delete group:', e);
            this.errorMessage = 'Failed to delete group';
          }
        },
        async confirmDeleteConversation() {
          this.deleteConversationDialog.open = false;
          const deletedId = this.effectiveConversationId;

          try {
            try {
              const token = localStorage.getItem('token');
              const cfg = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
              await this.$axios.delete(`/conversations/${deletedId}`, cfg);
            } catch (apiErr) {
              console.warn('Delete chat API not available or failed, proceeding locally', apiErr);
            }

            await this.loadConversationsList();

            const deletedIdStr = String(deletedId || '');
            const availableConversations = (this.allConversations || []).filter(conv => {
              const cid = String(conv?.id || conv?.conversationId || conv?.conversation_id || conv?.ID || '');
              return cid && cid !== deletedIdStr;
            });

            const pickNextConversationId = (list) => {
              if (!Array.isArray(list) || list.length === 0) return null;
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
              const sorted = [...list].sort((a, b) => tsOf(b) - tsOf(a));
              const top = sorted[0] || {};
              return top.id || top.conversationId || top.conversation_id || top.ID || null;
            };

            const nextConversationId = pickNextConversationId(availableConversations);

            if (this.embedded) {
              this.$emit('conversation-deleted', { deletedId, nextId: nextConversationId });
              if (nextConversationId) {
                this.$router.push({ path: '/home', query: { conv: nextConversationId } });
              } else {
                this.$router.push('/home');
              }
              return;
            }

            if (nextConversationId) {
              this.$router.push({ path: '/home', query: { conv: nextConversationId } });
            } else {
              this.$router.push('/home');
            }
          } catch (e) {
            console.error('Failed to delete conversation:', e);
            this.errorMessage = 'Failed to delete conversation';
          }
        },
        async confirmLeaveGroup() {
          this.leaveGroupDialog.open = false;
          
          try {
            const token = localStorage.getItem('token');
            const headers = token ? { Authorization: `Bearer ${token}` } : {};
            const axiosCfg = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
            const myUsername = this.getUsernameById(this.userId) || 'A user';
            const serverSystemMessage = `${myUsername} left the group chat`;
            try {
              await this.$axios.post(
                `/conversations/${this.effectiveConversationId}/messages`,
                { content: { type: 'text', value: this.toBase64(serverSystemMessage) } },
                axiosCfg
              );
              const localSystemMessage = 'You left the group chat';
              const nowIso = new Date().toISOString();
              this.conversation.messages = [
                ...(this.conversation?.messages || []),
                {
                  id: `temp-leave-${Date.now()}`,
                  timestamp: nowIso,
                  sender: { id: this.userId, username: myUsername },
                  content: { type: 'text', value: this.toBase64(localSystemMessage) }
                }
              ];
              try {
                const raw = localStorage.getItem('leftConversations') || '{}';
                let leftMap = {};
                try { leftMap = JSON.parse(raw) || {}; } catch { leftMap = {}; }
                leftMap[this.effectiveConversationId] = {
                  userId: this.userId,
                  leftAt: nowIso,
                  conversation: {
                    ...(this.conversation || {}),
                    messages: (this.conversation?.messages || []).filter(m => {
                      try { return new Date(m.timestamp).getTime() <= new Date(nowIso).getTime(); } catch { return true; }
                    })
                  }
                };
                localStorage.setItem('leftConversations', JSON.stringify(leftMap));
              } catch {}
              this.$nextTick(() => this.scrollToBottom());
            } catch (msgErr) {
              console.error('Could not send leave message:', msgErr);
            }
            await this.$axios.delete(`/groups/${this.effectiveConversationId}`, {
              headers,
              data: { userId: this.userId }
            });
            this.hasLeftGroup = true;

            this.showToast('You left the group');
          } catch (e) {
            console.error('Failed to leave group:', e);
            this.errorMessage = 'Failed to leave group: ' + (e.response?.data || e.message);
            this.showToast('Failed to leave group');
          }
        },
    onKeyDown(e) {
      if (e?.key === 'Escape' && this.forward.open) this.closeForward();
    },
    myReaction(message) {
      try {
        const mid = message?.id;
        const local = mid ? (this.tempMyReaction[mid] || '') : '';
        if (local) return String(local).toLowerCase();
        const uid = this.userId;
        const arr = message?.Reactions || message?.reactions || [];
        const mine = arr.find(r => (r.authorId || r.AuthorID || r.userId || r.user_id) === uid);
        return (mine?.type || mine?.Type || mine?.emoji || '').toLowerCase();
      } catch { return ''; }
    },
    getAllReactions(message) {
      try {
        const arr = message?.Reactions || message?.reactions || [];
        return arr.map(r => ({
          type: (r?.type || r?.Type || '').toLowerCase(),
          userId: r?.authorId || r?.AuthorID || r?.userId || '',
          username: this.getUsernameById(r?.authorId || r?.AuthorID || r?.userId || '')
        })).filter(r => r.type);
      } catch {
        return [];
      }
    },
    getUsernameById(userId) {
      if (!userId) return 'Unknown';
      const members = this.conversation?.members || [];
      const user = members.find(m => m.userId === userId || m.id === userId);
      if (user?.username) return user.username;
      const participants = this.conversation?.participants || [];
      const participant = participants.find(p => p.id === userId || p.userId === userId);
      if (participant?.username) return participant.username;
      return userId;
    },
    groupReactions(message) {
      try {
        const arr = message?.Reactions || message?.reactions || [];
        const map = new Map();
        for (const r of arr) {
          const type = (r?.type || r?.Type || '').toLowerCase();
          const uid = r?.authorId || r?.AuthorID || r?.userId || '';
          if (!type) continue;
          if (!map.has(type)) map.set(type, { type, users: [], count: 0, mine: false });
          const g = map.get(type);
          g.users.push(uid);
          g.count += 1;
          if (uid === this.userId) g.mine = true;
        }
        return Array.from(map.values());
      } catch {
        return [];
      }
    },
    getGroupedReactions(message) {
      try {
        const arr = message?.Reactions || message?.reactions || [];
        const map = new Map();
        for (const r of arr) {
          const type = (r?.type || r?.Type || '').toLowerCase();
          const uid = r?.authorId || r?.AuthorID || r?.userId || '';
          if (!type) continue;
          if (!map.has(type)) {
            map.set(type, { type, userIds: [], usernames: [], mine: false });
          }
          const g = map.get(type);
          g.userIds.push(uid);
          g.usernames.push(this.getUsernameById(uid));
          if (String(uid) === String(this.userId)) g.mine = true;
        }
        return Array.from(map.values());
      } catch {
        return [];
      }
    },
    getTotalReactionCount(message) {
      try {
        const arr = message?.Reactions || message?.reactions || [];
        return arr.length;
      } catch {
        return 0;
      }
    },
    async load() {
        this.errorMessage = null;
        try {
            const token = localStorage.getItem('token');
            const response = await this.$axios.get(`/conversations/${this.effectiveConversationId}`, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
            const serverConv = response.data || {};

            const raw = localStorage.getItem('leftConversations') || '{}';
            let leftMap = {};
            try { leftMap = JSON.parse(raw) || {}; } catch { leftMap = {}; }
            const snap = leftMap[this.effectiveConversationId];
            if (snap && String(snap.userId || '') === String(this.userId || '')) {
              this.hasLeftGroup = true;
              this.conversation = snap.conversation || serverConv;
            } else {
              this.conversation = serverConv;
            }
            this.$nextTick(() => {
              this.scrollToBottom();
              this.markRead();
            });
        } catch (error) {
            console.error('Error loading conversation:', error);
            const raw = localStorage.getItem('leftConversations') || '{}';
            let leftMap = {};
            try { leftMap = JSON.parse(raw) || {}; } catch { leftMap = {}; }
            const snap = leftMap[this.effectiveConversationId];
            if (snap && String(snap.userId || '') === String(this.userId || '')) {
              this.conversation = snap.conversation || {};
              this.hasLeftGroup = true;
              this.errorMessage = null;
              this.$nextTick(() => this.scrollToBottom());
            } else {
              this.errorMessage = 'Failed to load conversation';
            }
        } finally {
            this.loading = false;
        }
    },
    async loadConversationsList() {
        try {
            const token = localStorage.getItem('token');
            const res = await this.$axios.get('/conversations', token ? { headers: { Authorization: `Bearer ${token}` } } : {});
            this.allConversations = res.data || [];
      } catch (e) {
        console.error('Failed to load conversations list', e);
      }
    },
    showToast(msg) {
      this.toast = { show: true, msg, targetId: this.toast?.targetId || '' };
      setTimeout(() => { this.toast.show = false; }, 2000);
    },
    openToastTarget() {
      const id = this.toast?.targetId;
      if (id) this.$router.push(`/conversations/${id}`);
      this.toast = { show: false, msg: "", targetId: '' };
    },
    async markRead() {
      try {
        const token = localStorage.getItem('token');
        const headers = token ? { Authorization: `Bearer ${token}` } : {};
        const msgs = (this.conversation?.messages || []).filter(m => m && m.id && m.senderId !== this.userId);
        for (const m of msgs) {
          try {
            await this.$axios.post(`/conversations/${this.effectiveConversationId}/messages/${m.id}/status`, { status: 'read' }, { headers });
          } catch (e) {
          }
        }
      } catch {}
    },
    async send() {
        if (!this.canSend || this.sending) return;
        this.sending = true;
        this.errorMessage = null;
        try {
            const token = localStorage.getItem('token');
            const axiosCfg = token ? { headers: { Authorization: `Bearer ${token}` } } : {};

            let textToSend = this.newMessage || '';
            if (this.reply.active) {
              const quoted = `> ${this.reply.username ? '@' + this.reply.username + ': ' : ''}${this.reply.preview}`;
              textToSend = quoted + (textToSend ? `\n\n${textToSend}` : '');
            }

            const trimmedText = (textToSend || '').trim();
            const hasPhoto = !!this.photoAttachB64;

            if (trimmedText) {
              await this.$axios.post(
                `/conversations/${this.effectiveConversationId}/messages`,
                { content: { type: 'text', value: this.toBase64(trimmedText) } },
                axiosCfg
              );
            }

            if (hasPhoto) {
              await this.$axios.post(
                `/conversations/${this.effectiveConversationId}/messages`,
                { content: { type: 'image', value: this.photoAttachB64 } },
                axiosCfg
              );
            }

            this.newMessage = '';
            this.photoAttachB64 = '';
            if (this.$refs.fileInput) this.$refs.fileInput.value = '';
            this.reply = { active: false, preview: '', username: '' };
            this.showToast(hasPhoto && !trimmedText ? 'Photo sent.' : 'Message sent.');
            await this.load();
        } catch (error) {
            console.error('Error sending message:', error);
            this.errorMessage = 'Failed to send message';
        } finally {
            this.sending = false;
        }
        this.$nextTick(() => {
          this.$refs.messageInput?.focus();
        });
    },
    attachPhoto(e) {
      if (this.isGroupChat && !this.isMember) {
        this.photoAttachB64 = '';
        if (e?.target) e.target.value = '';
        this.showToast('You are no longer in this group');
        return;
      }
      const file = e?.target?.files?.[0];
      if (!file) { this.photoAttachB64 = ''; return; }
      if (!file.type.startsWith('image/')) { this.errorMessage = 'Please select an image'; return; }
      const max = 10 * 1024 * 1024;
      if (file.size > max) { this.errorMessage = 'Image too large (max 10MB)'; if (e?.target) e.target.value=''; return; }
      const reader = new FileReader();
      const inputEl = e?.target || null;
      reader.onload = () => {
        const result = reader.result || '';
        this.photoAttachB64 = typeof result === 'string' && result.includes(',') ? result.split(',')[1] : result;
      };
      reader.onerror = () => { this.errorMessage = 'Failed to read file'; };
      reader.readAsDataURL(file);
    },
    statusIcon(status) {
      const s = String(status || '').toLowerCase();
      if (s === 'read') return '✓✓';
      if (s === 'delivered') return '✓';
      return '✓';
    },
    statusClass(status) {
      const s = String(status || '').toLowerCase();
      return s === 'read' ? 'read' : (s === 'delivered' ? 'delivered' : 'sent');
    },
    resetFileInput(e) {
      if (e?.target) e.target.value = '';
    },
    messageText(message) {
      const type = (message?.content?.type || 'text').toLowerCase();
      if (type !== 'text') return '';
      return this.decodeText(message?.content?.value);
    },
    getReplyInfo(message) {
      const text = this.messageText(message);
      if (!text || !text.startsWith('>')) return null;
      
      const lines = text.split('\n');
      const quoteLine = lines[0];
      const match = quoteLine.match(/^>\s*@?(\S+):\s*(.*)$/);
      
      if (!match) return null;
      
      let preview = match[2];
      const actualText = lines.slice(2).join('\n').trim();
      
      return {
        username: match[1],
        preview: preview,
        actualMessage: actualText
      };
    },
    getActualMessageText(message) {
      const replyInfo = this.getReplyInfo(message);
      return replyInfo ? replyInfo.actualMessage : this.messageText(message);
    },
    isImageMessage(message) {
      const type = (message?.content?.type || '').toLowerCase();
      return type === 'image' && !!(message?.content?.value);
    },
    imageSrc(message) {
      const val = message?.content?.value || '';
      if (!val) return '';
      return val.startsWith('data:') ? val : `data:image/png;base64,${val}`;
    },
    makeLetterAvatar(name, size = 96) {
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
    reactionEmoji(type) {
      const map = { like: '👍', heart: '❤️', laugh: '😂', sad_face: '😢', angry_face: '😡' };
      return map[type] || type;
    },
    async react(messageId, type) {
      if (this.reactBusy[messageId]) return;
      this.$set ? this.$set(this.reactBusy, messageId, true) : (this.reactBusy[messageId] = true);
      try {
        const token = localStorage.getItem('token');
        const url = `/conversations/${this.effectiveConversationId}/messages/${messageId}/comment`;
        const current = this.myReaction((this.conversation?.messages || []).find(m => m.id === messageId)) || '';
        if (current === type) {
          await this.unreact(messageId, type);
          return;
        }
        if (current) {
          await this.$axios.delete(url, { data: { type: current }, ...(token ? { headers: { Authorization: `Bearer ${token}` } } : {}) });
        }
        await this.$axios.post(url, { type }, token ? { headers: { Authorization: `Bearer ${token}` } } : {});
        this.tempMyReaction[messageId] = type;
        this.showToast('Reacted');
        this.closePicker();
        setTimeout(() => { this.load(); }, 300);
      } catch (e) {
        console.error('Failed reaction', e);
        this.errorMessage = 'Failed to react';
      } finally {
        this.reactBusy[messageId] = false;
      }
    },
    async unreact(messageId, type) {
      if (this.reactBusy[messageId]) return;
      this.$set ? this.$set(this.reactBusy, messageId, true) : (this.reactBusy[messageId] = true);
      try {
        const token = localStorage.getItem('token');
        const url = `/conversations/${this.effectiveConversationId}/messages/${messageId}/comment`;
        await this.$axios.delete(url, { data: { type }, ...(token ? { headers: { Authorization: `Bearer ${token}` } } : {}) });
        delete this.tempMyReaction[messageId];
        this.showToast('Removed reaction');
        this.closePicker();
        setTimeout(() => { this.load(); }, 300);
      } catch (e) {
        console.error('Failed to remove reaction', e);
        this.errorMessage = 'Failed to remove reaction';
      } finally {
        this.reactBusy[messageId] = false;
      }
    },
   async del(messageId) {
    if (!messageId) return;
    const pairedId = this.findPairedReplyStub(messageId) || null;
    this.deleteDialog = { open: true, messageId, pairedId };
    },
    async confirmDelete() {
    const messageId = this.deleteDialog.messageId;
    const pairedId = this.deleteDialog.pairedId;
    this.deleteDialog = { open: false, messageId: null, pairedId: null };
    if (!messageId) return;
    const token = localStorage.getItem('token');
    const cfg = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
    let ok = true;
    try {
      await this.$axios.delete(`/conversations/${this.effectiveConversationId}/messages/${messageId}`, cfg);
    } catch (e) {
      ok = false;
      console.error('Failed to delete message', e);
      this.errorMessage = 'Failed to delete message';
    }
    if (pairedId) {
      try {
        await this.$axios.delete(`/conversations/${this.effectiveConversationId}/messages/${pairedId}`, cfg);
      } catch (e) {
        ok = false;
        console.error('Failed to delete paired message', e);
      }
    }
    this.showToast(pairedId ? (ok ? 'Message and reply deleted.' : 'Delete partially failed.') : (ok ? 'Message deleted.' : 'Delete failed.'));
    await this.load();
    },
    cancelDelete() {
      this.deleteDialog = { open: false, messageId: null, pairedId: null };
    },

    openForward(messageId) {
      try {
        this.$router.push({ path: '/home', query: { forward: messageId, from: this.effectiveConversationId } });
      } catch {}
    },
    openReply(message) {
      const actualText = (this.getActualMessageText(message) || '').trim();
      const hasImage = this.isImageMessage(message);

        let preview = '';
        if (hasImage && actualText) {
          const suffix = ' • Photo';
          const max = 80 - suffix.length;
          const truncated = actualText.length > max ? (actualText.slice(0, Math.max(0, max - 3)) + '...') : actualText;
          preview = truncated + suffix;
        } else if (hasImage) {
          preview = 'Photo';
        } else {
          preview = actualText;
        }

        const username = message?.sender?.username || '';
        this.reply = { active: true, preview, username };
        this.$nextTick(() => this.$refs.messageInput?.focus());
    },
    cancelReply() {
        this.reply = { active: false, preview: '', username: '' };
    },
    removeMyReaction(message) {
      try {
        const type = this.myReaction(message);
        if (!type) return;
        this.unreact(message.id, type);
      } catch {}
    },
    removeMyReaction(message) {
      try {
        const type = this.myReaction(message);
        if (!type) return;
        this.unreact(message.id, type);
      } catch {}
    },
    closeForward() {
        this.forward = { open: false, messageId: null, target: '', newUsername: '', suggestions: [], suggestTimer: null, suggestLoading: false, selectedUserId: '' };
    },
    openUserProfileModal() {
        if (!this.isGroupChat) {
            const peerName = this.conversation?.name || '';
            const peerPhoto = this.conversation?.profilePhoto || this.conversation?.photo || null;
            
            this.userProfileModal = {
                open: true,
                username: peerName,
                photo: peerPhoto ? `data:image/png;base64,${peerPhoto}` : null,
                description: this.conversation?.description || 'Hey, I\'m using Echo!'
            };
        }
    },
    closeUserProfileModal() {
        this.userProfileModal = { open: false, username: '', photo: null, description: '' };
    },
    async doForwardNew() {
        if (!this.forward.messageId || !this.canForwardNew) return;
        this.forwarding = true;
        try {
            const username = (this.forward.newUsername || '').trim();
            const token = localStorage.getItem('token');
            const headers = token ? { Authorization: `Bearer ${token}` } : {};

            let userId = this.forward.selectedUserId || '';
            if (!userId) {
              const sr = await this.$axios.get(`/searchby?user=${encodeURIComponent(username)}`, { headers });
              const users = (sr?.data?.users || []).filter(u => u && u.id && (u.username || '').toLowerCase() === username.toLowerCase());
              userId = users?.[0]?.id || '';
            }
            if (!userId) {
                this.errorMessage = 'User not found';
                return;
            }

            const cd = await this.$axios.post('/direct-conversations', { peerUserId: userId }, { headers });
            const targetId = cd?.data?.conversationId;
            if (!targetId) {
                this.errorMessage = 'Failed to create conversation';
                return;
            }

            await this.$axios.post(
              `/conversations/${this.effectiveConversationId}/messages/${this.forward.messageId}/forward`,
              { targetConversationId: targetId },
              { headers }
            );
            this.toast = { show: true, msg: 'Message forwarded.', targetId };
            setTimeout(() => { this.toast.show = false; }, 2000);
            this.closeForward();
        } catch (e) {
            console.error('Failed to forward to new user', e);
            this.errorMessage = 'Failed to forward';
        } finally {
            this.forwarding = false;
            this.$nextTick(() => { this.$refs.messageInput?.focus(); });
        }
    },
    async selectForwardUser(user) {
        if (!user || !this.forward.messageId) return;
        this.forwarding = true;
        try {
            const token = localStorage.getItem('token');
            const headers = token ? { Authorization: `Bearer ${token}` } : {};
            
            const response = await this.$axios.post('/direct-conversations', { peerUserId: user.id }, { headers });
            const conv = response?.data;
            const targetId = conv?.id || conv?.ID || conv?.conversationId || conv?.conversation_id;
            
            if (!targetId) {
                console.error('Invalid response from direct-conversations:', response);
                this.errorMessage = 'Failed to create conversation';
                this.forwarding = false;
                return;
            }

            await this.$axios.post(
              `/conversations/${this.effectiveConversationId}/messages/${this.forward.messageId}/forward`,
              { targetConversationId: targetId },
              { headers }
            );
            
            this.closeForward();
            this.$router.push(`/conversations/${targetId}`);
        } catch (e) {
            console.error('Failed to forward to user', e);
            console.error('Error response:', e.response?.data);
            this.errorMessage = e.response?.data?.error || e.response?.data?.message || 'Failed to forward message';
        } finally {
            this.forwarding = false;
        }
    },
    async forwardToConversation(conversationId) {
        if (!this.forward.messageId || !conversationId) return;
        this.forwarding = true;
        try {
            const token = localStorage.getItem('token');
            await this.$axios.post(
              `/conversations/${this.effectiveConversationId}/messages/${this.forward.messageId}/forward`,
              { targetConversationId: conversationId },
              token ? { headers: { Authorization: `Bearer ${token}` } } : {}
            );
            this.closeForward();
            if (this.$route.path !== `/conversations/${conversationId}`) {
              this.$router.push(`/conversations/${conversationId}`);
            } else {
              await this.load();
            }
        } catch (e) {
            console.error('Failed to forward message', e);
            this.errorMessage = 'Failed to forward message';
        } finally {
            this.forwarding = false;
        }
    },
    onForwardUserInput() {
      this.forward.selectedUserId = '';
      const q = (this.forward.newUsername || '').trim();
      if (this.forward.suggestTimer) clearTimeout(this.forward.suggestTimer);
      if (q.length < 1) { this.forward.suggestions = []; this.forward.suggestLoading = false; return; }
      this.forward.suggestLoading = true;
      this.forward.suggestTimer = setTimeout(async () => {
        try {
          const token = localStorage.getItem('token');
          const headers = token ? { Authorization: `Bearer ${token}` } : {};
          const res = await this.$axios.get(`/searchby?user=${encodeURIComponent(q)}`, { headers });
          const all = res?.data?.users || [];
          this.forward.suggestions = all.filter(u => u && u.id && u.id !== this.userId).slice(0, 10);
        } catch { this.forward.suggestions = []; }
        finally { this.forward.suggestLoading = false; }
      }, 250);
    },
    isOwn(message) {
      try {
        const sid = message?.sender?.id || message?.sender?.ID || message?.senderId || '';
        return sid === this.userId;
      } catch { return false; }
    },
    formatTime(timestamp) {
        if (!timestamp) return '';
      try {
        const date = new Date(timestamp);
        return date.toLocaleTimeString('it-IT', { hour: '2-digit', minute: '2-digit' });
      } catch { return timestamp; }
    },
    getMessageDate(timestamp) {
      if (!timestamp) return '';
      try {
        const date = new Date(timestamp);
        return date.toDateString();
      } catch { return ''; }
    },
    getCreationTimestamp() {
      try {
        const ts = this.conversation?.createdAt || this.conversation?.CreatedAt || (this.conversation?.messages?.[0]?.timestamp || null);
        return ts || null;
      } catch { return null; }
    },
    formatDate(timestamp) {
      if (!timestamp) return '';
      try {
        const date = new Date(timestamp);
        const today = new Date();
        const yesterday = new Date(today);
        yesterday.setDate(yesterday.getDate() - 1);

        const isSameDay = (d1, d2) => 
          d1.getDate() === d2.getDate() && 
          d1.getMonth() === d2.getMonth() && 
          d1.getFullYear() === d2.getFullYear();

        if (isSameDay(date, today)) {
          return 'Oggi';
        }

        if (isSameDay(date, yesterday)) {
          return 'Ieri';
        }

        const monthNames = ['Gennaio', 'Febbraio', 'Marzo', 'Aprile', 'Maggio', 'Giugno',
                           'Luglio', 'Agosto', 'Settembre', 'Ottobre', 'Novembre', 'Dicembre'];
        
        const day = date.getDate();
        const month = monthNames[date.getMonth()];
        const year = date.getFullYear();

        if (year === today.getFullYear()) {
          return `${day} ${month}`;
        } else {
          return `${day} ${month} ${year}`;
        }
      } catch { return timestamp; }
    },
    toBase64(str) {
        const bytes = new TextEncoder().encode(str);
      let binary = '';
      bytes.forEach(b => binary += String.fromCharCode(b));
      return btoa(binary);
    },
    decodeText(b64) {
      if (!b64) return '';
      try {
        const bin = atob(b64);
        const bytes = Uint8Array.from(bin, c => c.charCodeAt(0));
        return new TextDecoder().decode(bytes);
      } catch { return ''; }
    },
    findPairedReplyStub(imageMessageId) {
      try {
        const arr = this.conversation?.messages || [];
        const idx = arr.findIndex(m => m && m.id === imageMessageId);
        if (idx <= 0) return '';
        const imageMsg = arr[idx];
        const prev = arr[idx - 1];
        if (!prev) return '';
        const sameSender = (prev?.sender?.id || prev?.senderId) === (imageMsg?.sender?.id || imageMsg?.senderId);
        const isText = String(prev?.content?.type || 'text').toLowerCase() === 'text';
        const ri = this.getReplyInfo(prev);
        const replyOnly = !!ri && (!ri.actualMessage || ri.actualMessage.length === 0);
        const near = this.isNearSameDay(prev?.timestamp, imageMsg?.timestamp);
        if (sameSender && isText && replyOnly && near) return prev.id;
        return '';
      } catch { return ''; }
    },
    isNearSameDay(ts1, ts2) {
      try {
        const d1 = new Date(ts1);
        const d2 = new Date(ts2);
        const sameDay = d1.getFullYear() === d2.getFullYear() && d1.getMonth() === d2.getMonth() && d1.getDate() === d2.getDate();
        const diff = Math.abs(d2.getTime() - d1.getTime());
        return sameDay && diff <= 2 * 60 * 1000;
      } catch { return false; }
    },
    scrollToBottom() {
      const el = this.$refs.scrollArea;
      if (el) el.scrollTop = el.scrollHeight;
    },
    openFilePicker() {
      if (this.isGroupChat && !this.isMember) {
        this.showToast('You are no longer in this group');
        return;
      }
      this.$refs.fileInput?.click();
    },
    togglePicker(messageId) {
      const cur = this.reactionPicker.openFor || '';
      this.reactionPicker.openFor = cur === messageId ? '' : messageId;
    },
    closePicker() {
      this.reactionPicker.openFor = '';
    },
    async closeGroupEdit(payload) {
      this.groupEditOpen = false;
      if (payload?.updated) {
        this.loading = true;
        await this.load();
        this.$emit('group-updated', { convId: this.effectiveConversationId });
      }
    },
    onOutsideClick(e) {
      try {
        if (!this.reactionPicker.openFor) return;
        const el = this.$el;
        const t = e?.target;
        if (!el || !t) { this.closePicker(); return; }
        const insideTrigger = t.closest && (t.closest('.reaction-trigger') || t.closest('.reaction-picker'));
        if (insideTrigger && el.contains(insideTrigger)) return;
        this.closePicker();
      } catch { this.closePicker(); }
    },
  },
  watch: {
    effectiveConversationId(newId, oldId) {
      if (newId && newId !== oldId) {
        this.load();
      }
    }
  },
  mounted() {
    this.load();
    try { window.addEventListener('keydown', this.onKeyDown); } catch {}
    try { window.addEventListener('click', this.onOutsideClick, { capture: true }); } catch {}
    this.pollId = setInterval(() => this.load(), 2000);
    this.$nextTick(() => {
      this.$refs.messageInput?.focus();
    });
  },
  unmounted() {
    if (this.pollId) clearInterval(this.pollId);
    try { window.removeEventListener('keydown', this.onKeyDown); } catch {}
    try { window.removeEventListener('click', this.onOutsideClick, { capture: true }); } catch {}
  },
};
</script>

<style scoped>
.conversation {
  display: grid;
  grid-template-rows: auto 1fr auto;
  height: 100%;
  max-height: 100%;
  background: var(--bg);
  color: var(--text);
  overflow: hidden;
  border-radius: var(--radius) var(--radius) var(--radius) 0;
}
.conv-header {
  display: flex;
  align-items: center;
  gap: .75rem;
  padding: .75rem 1rem;
  border-bottom: 1px solid var(--border);
}
.header-actions { margin-left: auto; }
.back { text-decoration: none; color: var(--text-dim); }
.peer { display: flex; flex-direction: row; align-items: center; gap: .75rem; padding: .5rem; }
.avatar { width: 48px; height: 48px; border-radius: 50%; object-fit: cover; border: 2px solid var(--accent); box-shadow: 0 0 6px var(--accent); }
.meta { display: grid; text-align: left; }
.name { margin: 0; font-size: 1rem; }
.muted { color: var(--text-dim); font-size: .85rem; }
.messages {
  overflow-y: auto;
  padding: 1rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  background: var(--bg);
  position: relative;
  z-index: 1;
  min-height: 0;
}
.date-separator {
  display: flex;
  justify-content: center;
  align-items: center;
  margin: 1.5rem 0;
}
.date-badge {
  padding: 0.4rem 1rem;
  background: linear-gradient(180deg, rgba(255,255,255,0.06), rgba(255,255,255,0.03));
  border: 1px solid var(--border);
  border-radius: 20px;
  color: var(--text);
  font-size: 0.8rem;
  font-weight: 600;
  box-shadow: var(--shadow);
  backdrop-filter: blur(8px);
  text-align: center;
}
.msg-row { 
  display: flex;
  justify-content: flex-start;
  margin-bottom: 1rem;
  position: relative;
}
.messages .msg-row:last-child { margin-bottom: 0; }
.msg-row.own { 
  justify-content: flex-end;
}
.bubble {
  max-width: 70ch;
  padding: .6rem .7rem;
  border-radius: 12px;
  background: var(--bg-alt);
  border: 1px solid var(--border);
  box-shadow: 0 0 10px rgba(0,0,0,.25);
  position: relative;
  z-index: 2;
}
.msg-row.own .bubble {
  background: color-mix(in oklab, var(--bg-alt) 65%, var(--accent) 35%);
  border-color: color-mix(in oklab, var(--border) 30%, var(--accent) 70%);
}
.sender-name { 
  font-size: .8rem; 
  font-weight: 700; 
  color: var(--accent); 
  margin-bottom: .35rem; 
  display: block;
}
.reply-container {
  padding: .5rem .65rem;
  margin-bottom: .5rem;
  background: rgba(0, 0, 0, 0.2);
  border-left: 3px solid var(--accent);
  border-radius: 8px;
}
.reply-to-username {
  font-size: .75rem;
  font-weight: 700;
  color: var(--accent);
  margin-bottom: .25rem;
}
.reply-to-message {
  font-size: .8rem;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.fwd { 
  display: flex; 
  align-items: center; 
  gap: .35rem; 
  font-size: .75rem; 
  color: var(--text-dim); 
  margin-bottom: .25rem; 
}
.fwd-icon {
  width: 14px;
  height: 14px;
  color: var(--text-dim);
}
.text { white-space: pre-wrap; word-break: break-word; }
.image img, .attachment img { max-width: 420px; border-radius: 8px; display: block; }
.meta-line { margin-top: .35rem; font-size: .75rem; color: var(--text-dim); display: flex; justify-content: flex-end; gap: .35rem; align-items: center; }
.status { margin-left: .25rem; }
.status.sent { color: var(--text-dim); }
.status.delivered { color: var(--text-dim); }
.status.read { color: var(--accent-alt); text-shadow: 0 0 6px var(--accent-alt); }
.actions { margin-top: .35rem; display: flex; gap: .5rem; }
.link { background: transparent; border: none; color: var(--accent); cursor: pointer; padding: 0; }
.link.danger { color: #ef4444; }
.actions, .actions * { pointer-events: auto; }

.emoji { transition: transform .12s ease, opacity .12s ease, color .12s ease; }
.emoji.active { transform: scale(1.1); color: var(--accent-alt); text-shadow: 0 0 8px var(--accent-alt); }
.emoji.busy { opacity: .6; pointer-events: none; }
.reactions { margin-top: .25rem; display: flex; gap: .35rem; flex-wrap: wrap; }
.rx-chip { font-size: .85rem; background: var(--bg); border: 1px solid var(--border); border-radius: 12px; padding: .1rem .4rem; color: var(--text-dim); }
.rx-chip.mine { border-color: var(--accent-alt); color: var(--accent-alt); box-shadow: 0 0 6px var(--accent-alt); }
.reaction-trigger {
  position: absolute;
  top: calc(50% - 20px);
  transform: translateY(-50%);
  width: 26px;
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
  text-align: center;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--accent);
  font-weight: 800;
  font-size: 1.15rem;
  cursor: pointer;
  opacity: 0;
  transition: opacity .15s ease, box-shadow .15s ease;
  z-index: 3;
}
.msg-row:hover .reaction-trigger { opacity: 1; }
.reaction-trigger.open { opacity: 1; }
.reaction-trigger.left { left: -32px; }
.reaction-trigger.right { right: -32px; }
.reaction-trigger:hover { box-shadow: 0 0 8px rgba(0,229,255,.35); }

.reaction-picker {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  display: flex;
  flex-direction: column;
  gap: .25rem;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: .35rem .4rem;
  box-shadow: var(--shadow);
  z-index: 4;
}
.reaction-picker.left { left: -32px; transform: translate(-120%, -50%); }
.reaction-picker.right { right: -32px; transform: translate(120%, -50%); }
.reaction-picker .rx {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 1rem;
  line-height: 1;
  padding: .15rem .25rem;
  border-radius: 8px;
  color: var(--text);
}
.reaction-picker .rx.active { color: var(--accent-alt); text-shadow: 0 0 6px var(--accent-alt); }

.reactions-container {
  position: absolute;
  bottom: -14px;
  right: 8px;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: .2rem .5rem;
  display: flex;
  align-items: center;
  gap: .3rem;
  box-shadow: var(--shadow);
  z-index: 2;
}

.reaction-group-wrapper {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.reaction-group {
  font-size: .95rem;
  line-height: 1;
  cursor: pointer;
  position: relative;
  transition: transform .12s ease;
}

.reaction-group:hover {
  transform: scale(1.2);
}

.reaction-group.mine {
  color: var(--accent-alt);
  text-shadow: 0 0 4px var(--accent-alt);
}

.reaction-tooltip {
  position: absolute;
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  background: var(--bg-alt);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: .5rem .65rem;
  margin-bottom: .5rem;
  white-space: nowrap;
  font-size: .8rem;
  color: var(--text);
  z-index: 10;
  box-shadow: 0 4px 12px rgba(0, 0, 0, .3);
  opacity: 0;
  pointer-events: none;
  transition: opacity .15s ease;
}

.reaction-group-wrapper:hover .reaction-tooltip {
  opacity: 1;
  pointer-events: auto;
}

.tooltip-label {
  font-weight: 700;
  color: var(--accent);
  margin-bottom: .2rem;
}

.tooltip-usernames {
  color: var(--text-dim);
}

.reaction-count {
  color: var(--text-dim);
  font-size: .8rem;
  font-weight: 600;
  padding-left: .1rem;
}
.composer {
  display: flex;
  flex-direction: column;
  gap: .5rem;
  padding: .75rem;
  border-top: 1px solid var(--border);
  background: var(--bg-alt);
}
.file-input { display: none; }
.reply-banner {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: .75rem;
  padding: .65rem .75rem;
  background: linear-gradient(180deg, rgba(255,255,255,0.04), rgba(255,255,255,0.02));
  border: 1px solid var(--border);
  border-radius: 12px;
  color: var(--text);
  margin-bottom: .25rem;
}
.reply-content {
  flex: 1;
  min-width: 0;
}
.reply-username {
  font-size: .85rem;
  font-weight: 700;
  color: var(--accent);
  margin-bottom: .25rem;
}
.reply-message {
  font-size: .85rem;
  color: var(--text-dim);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}
.reply-close {
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  font-size: 1.2rem;
  padding: 0;
  line-height: 1;
  flex-shrink: 0;
}
.reply-close:hover { color: var(--text); }
.input-row {
  display: flex;
  gap: .5rem;
  align-items: center;
}
.input {
  flex: 1;
  padding: .6rem .7rem;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--text);
}
.btn {
  padding: .55rem .9rem;
  border-radius: var(--radius);
  border: none;
  background: var(--accent);
  color: #000;
  font-weight: 700;
}
.attach-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  border: 1px solid var(--accent);
  background: rgba(0, 229, 255, 0.08);
  color: var(--accent);
  font-size: 1.1rem;
  cursor: pointer;
  transition: background .15s ease, transform .12s ease, box-shadow .15s ease;
}
.attach-btn:hover { background: rgba(0, 229, 255, 0.15); box-shadow: 0 0 10px rgba(0, 229, 255, 0.25); }
.attach-btn:active { transform: translateY(1px) scale(0.98); }
.attach-btn:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.attach-icon {
  width: 22px;
  height: 22px;
  stroke: var(--accent);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
  fill: none;
}
.btn:disabled { opacity: .6; cursor: not-allowed; }

.forward-overlay { position: fixed; inset: 0; background: rgba(0,0,0,.45); display: grid; place-items: center; z-index: 2000; }
.forward-card { background: var(--bg); border: 1px solid var(--border); border-radius: 12px; padding: 1.25rem; width: min(92vw, 480px); color: var(--text); box-shadow: var(--shadow); display: grid; gap: .8rem; z-index: 2001; max-height: 80vh; overflow-y: auto; }
.forward-search { position: relative; }
.forward-suggestions { position: absolute; top: 100%; left: 0; right: 0; background: var(--bg); border: 1px solid var(--border); border-radius: 8px; margin-top: .25rem; max-height: 240px; overflow-y: auto; z-index: 10; box-shadow: 0 4px 12px rgba(0,0,0,.15); }
.btn.danger {
  background: rgba(239, 68, 68, 0.15);
  border: 1.5px solid #ef4444;
  color: #ef4444;
}
.forward-item { padding: .75rem 1rem; cursor: pointer; border-bottom: 1px solid var(--border); transition: background .15s; }
.forward-item:last-child { border-bottom: none; }
.forward-item:hover { background: var(--bg-hover); }
.forward-item .item-name { font-weight: 600; color: var(--text); }
.recent-chats { display: grid; gap: .35rem; }
.recent-chats h4 { margin: .5rem 0 .35rem; font-size: .9rem; color: var(--text-dim); font-weight: 600; text-transform: uppercase; letter-spacing: .5px; }
.select { width: 100%; padding: .5rem; border: 1px solid var(--border); border-radius: var(--radius); background: var(--bg-alt); color: var(--text); }
.forward-actions { display: flex; gap: .5rem; justify-content: flex-end; margin-top: .5rem; }
.btn.secondary { background: var(--bg-alt); color: var(--text); border: 1px solid var(--border); }

.participants-list { display: grid; gap: .65rem; max-height: 400px; overflow-y: auto; padding: .5rem; }
.participant-item { 
  display: flex; 
  align-items: center; 
  gap: .85rem; 
  padding: .65rem .75rem; 
  background: var(--bg-hover);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  transition: background .15s;
}
.participant-item:hover { background: color-mix(in oklab, var(--bg-hover) 85%, var(--accent) 15%); }
.participant-avatar {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  overflow: hidden;
  background: var(--bg);
  flex-shrink: 0;
  border: 2px solid var(--accent);
  box-shadow: 0 0 6px rgba(0,229,255,0.3);
}
.participant-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.participant-name { 
  font-weight: 600; 
  color: var(--text);
  font-size: .95rem;
}
.hint { font-size: .8rem; margin-top: .25rem; }

.toast {
  position: fixed;
  bottom: 2rem;
  left: 50%;
  transform: translateX(-50%);
  background: var(--bg-alt);
  color: var(--accent);
  padding: 0.75rem 1.5rem;
  border-radius: var(--radius);
  box-shadow: var(--shadow);
  font-weight: bold;
  z-index: 1000;
  opacity: 0.95;
  pointer-events: none;
  transition: opacity 0.3s;
}

.delete-overlay { 
  position: fixed; 
  inset: 0; 
  background: rgba(0,0,0,.6); 
  display: grid; 
  place-items: center; 
  z-index: 2000; 
  backdrop-filter: blur(4px);
}
.delete-card { 
  background: var(--bg); 
  border: 1px solid var(--border); 
  border-radius: 16px; 
  padding: 1.5rem; 
  width: min(92vw, 420px); 
  color: var(--text); 
  box-shadow: var(--shadow); 
  display: grid; 
  gap: 1rem; 
  z-index: 2001; 
}
.delete-card h3 { 
  margin: 0; 
  font-size: 1.25rem; 
  color: var(--text); 
}
.delete-card p { 
  margin: 0; 
  color: var(--text-dim); 
  line-height: 1.5; 
}
.delete-actions { 
  display: flex; 
  gap: .75rem; 
  justify-content: flex-end; 
}
.btn.danger { 
  background: rgba(239, 68, 68, 0.15); 
  color: #ef4444; 
  border: 1.5px solid #ef4444;
}
.btn.danger:hover { 
  background: rgba(239, 68, 68, 0.25); 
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
  width: min(96vw, 860px);
  max-height: 90vh;
  overflow-y: auto;
  border-radius: 16px;
  box-shadow: 0 20px 60px rgba(0,0,0,.45);
}

.profile-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,.65);
  display: grid;
  place-items: center;
  z-index: 3000;
  backdrop-filter: blur(4px);
}

.profile-modal-card {
  position: relative;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: 2rem 1.5rem;
  width: min(320px, 92vw);
  box-shadow: 0 20px 60px rgba(0,0,0,.45);
}

.close-btn {
  position: absolute;
  top: 0.75rem;
  right: 0.75rem;
  background: transparent;
  border: none;
  color: var(--text);
  font-size: 2rem;
  cursor: pointer;
  line-height: 1;
  padding: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  transition: background .15s ease;
}

.close-btn:hover {
  background: var(--bg-hover);
}

.profile-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  text-align: center;
}

.profile-photo {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  object-fit: cover;
  border: 3px solid var(--accent);
  box-shadow: 0 0 12px var(--accent);
  background: var(--bg-alt);
}

.profile-photo-default {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  background: var(--bg-alt);
  border: 3px solid var(--accent);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 3rem;
  font-weight: 700;
  color: var(--accent);
  box-shadow: 0 0 12px var(--accent);
}

.profile-username {
  margin: 0.5rem 0 0;
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--text);
}

.profile-description {
  margin: 0.5rem 0 0;
  font-size: 0.95rem;
  color: var(--text-dim);
  font-style: italic;
  line-height: 1.4;
}

</style>
