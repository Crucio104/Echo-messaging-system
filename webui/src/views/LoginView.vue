<template>
  <div class="login-container d-flex justify-content-center align-items-center">
    <div class="card p-4 login card">
      <h2 class="text-center mb-3 welcome-title">Hello there!<br/>Welcome to Echo</h2>
      <div class="mb-3">
        <input 
          v-model="username"
          type="text"
          class="form-control"
          placeholder="Enter your username"
          @keyup.enter="doLogin"
        />
      </div>
      <ErrorMsg v-if="error" :msg="error" />
      <button class="btn btn-primary w-100" @click="doLogin">Login</button>
    </div>
  </div>
</template>

<script>
export default {
  data() {
    try {
      const preserve = localStorage.getItem('leftConversations');
      localStorage.clear();
      if (preserve) localStorage.setItem('leftConversations', preserve);
    } catch (e) {}
    return {
      error: null,
      username: '',
    };
  },
  methods: {
    async doLogin() {
      const name = this.username.trim();
      if (!name) {
        this.error = "Username cannot be empty";
        return;
      }

      try {
        const response = await this.$axios.post('/login', {
          name: name,
        }, {
          headers: {
            'Content-Type': 'application/json',
          },
        });

        const data = response.data || {};
        const token = data.identifier || data.token;
        const userId = data.id;
        const username = data.username;
        const photo = data.photo;

        if (token && userId && username) {
          localStorage.setItem('token', token);
          try { localStorage.removeItem('accessToken'); } catch (e) {}
          localStorage.setItem('username', username);
          localStorage.setItem('userId', userId);
          
          if (photo && typeof photo === 'string' && photo.length > 0) {
            localStorage.setItem('userPhoto', `data:image/png;base64,${photo}`);
          } else {
            localStorage.setItem('userPhoto', '/nopfp.png');
          }
          
          try { this.$axios.defaults.headers.common['Authorization'] = `Bearer ${token}` } catch (e) {}
          const redirect = this.$route.query.redirect || '/home';
          this.$router.push(redirect);
        } else {
          this.error = 'Login failed: Invalid response from server';
        }

      } catch (error) {
        if (error.response && error.response.status === 400) {
          this.error = 'Login failed: Invalid username';
        } else {
          this.error = 'Login failed: ' + (error.message || 'Unknown error');
        }
      }
    },
  },
};
</script>

<style scoped>
.login-container {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: var(--bg);
  color: var(--text);
  font-family: 'Segoe UI', Roboto, sans-serif;
}

.card {
  max-width: 400px;
  width: 100%;
  background: var(--bg-alt);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow);
}

.form-control {
  background: var(--bg-hover);
  border: 1px solid var(--border);
  color: var(--text);
  border-radius: var(--radius);
  padding: 0.75rem;
  transition: 0.2s;
}
.form-control:focus {
  background: #2d2d2d;
  border-color: var(--accent);
  box-shadow: 0 0 8px var(--accent);
  color: var(--text);
}

.btn-primary {
  background: var(--accent);
  border: none;
  border-radius: var(--radius);
  padding: 0.75rem;
  font-weight: bold;
  transition: 0.2s;
}
.btn-primary:hover {
  background: var(--accent-alt); /* switch to neon cyan on hover */
  box-shadow: 0 0 10px var(--accent-alt);
}

.welcome-title {
  color: var(--accent);
  font-weight: 700;
  letter-spacing: 0.5px;
}
</style>
