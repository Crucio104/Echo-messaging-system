<script setup>
import { RouterLink, RouterView, useRouter } from 'vue-router'
import axios from './services/axios.js'
import EchoLogo from '@/assets/Echo.png'

const router = useRouter()

const logout = () => {
	try {
		const preserve = localStorage.getItem('leftConversations');
		localStorage.clear();
		if (preserve) localStorage.setItem('leftConversations', preserve);
	} catch (e) {}
	try { delete axios.defaults.headers.common['Authorization'] } catch (e) {}
	router.push('/login')
}
</script>
<script>
export default {}
</script>

<template>

	<header class="app-topbar sticky-top shadow">
		<div class="app-brand">
			<img :src="EchoLogo" alt="Echo logo" class="app-brand-logo" />
			<span class="fw-semibold brand-text">Echo</span>
		</div>
		<button class="navbar-toggler d-md-none" type="button" data-bs-toggle="collapse" data-bs-target="#sidebarMenu" aria-controls="sidebarMenu" aria-expanded="false" aria-label="Toggle navigation">
			<span class="navbar-toggler-icon"></span>
		</button>
	</header>

	<div class="container-fluid">
		<div class="row">
			<nav v-if="$route.path !== '/login'" id="sidebarMenu" class="col-md-3 col-lg-2 d-md-block sidebar collapse glass rounded-4">
				<div class="position-sticky pt-3 sidebar-sticky d-flex flex-column h-100">
					<h6 class="sidebar-heading d-flex justify-content-between align-items-center px-3 mt-4 mb-1 text-muted text-uppercase">
						<span>General</span>
					</h6>
					<ul class="nav flex-column">
						<li class="nav-item">
							<RouterLink to="/home" class="nav-link">
								<svg class="feather"><use href="/feather-sprite-v4.29.0.svg#home"/></svg>
								Home
							</RouterLink>
						</li>
						<li class="nav-item">
							<RouterLink to="/profile" class="nav-link">
								<svg class="feather"><use href="/feather-sprite-v4.29.0.svg#user"/></svg>
								Your profile
							</RouterLink>
						</li>
						<li class="nav-item">
							<RouterLink to="/users" class="nav-link">
								<svg class="feather"><use href="/feather-sprite-v4.29.0.svg#users"/></svg>
								Users
							</RouterLink>
						</li>
						<li class="nav-item">
							<button type="button" class="nav-link nav-btn text-start d-flex align-items-center gap-2" @click="logout">
								<svg class="feather"><use href="/feather-sprite-v4.29.0.svg#log-out"/></svg>
								<span>Logout</span>
							</button>
						</li>
					</ul>

					<div class="mt-auto">
						<h6 class="sidebar-heading d-flex justify-content-between align-items-center px-3 mt-4 mb-1 text-muted text-uppercase">
							<span>Actions</span>
						</h6>
						<ul class="nav flex-column mb-3">
							<li class="nav-item">
								<RouterLink to="/groups/create" class="nav-link">
									<svg class="feather"><use href="/feather-sprite-v4.29.0.svg#plus-circle"/></svg>
									Create Group
								</RouterLink>
							</li>
						</ul>
					</div>
				</div>
			</nav>

			<main :class="$route.path === '/login' ? 'col-12' : 'col-md-9 ms-sm-auto col-lg-10'" class="px-md-4">
				<RouterView />
			</main>
		</div>
	</div>
</template>

<style>
.brand-text {
	color: var(--accent);
	font-size: 1.5rem;
	line-height: 1;
}

.app-topbar {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 1rem;
	padding: .65rem 1rem;
	background: var(--bg-alt);
	border-bottom: 1px solid var(--border);
	border-radius: 0;
	z-index: 1200;
}

.app-brand {
	display: flex;
	align-items: center;
	gap: .5rem;
	padding: .35rem .75rem;
	background: transparent;
	border-radius: 0;
}

.app-brand-logo {
	height: 48px;
	width: auto;
}

.sidebar {
	border-radius: 0 !important;
}
</style>


