<template>
    <div class="min-h-screen bg-white text-gray-900 dark:bg-gray-900 dark:text-gray-100">
        <header class="border-b border-gray-100 dark:border-gray-800 pt-safe-top">
            <div class="mx-auto flex h-16 max-w-7xl items-center justify-between gap-4 px-5 md:grid md:grid-cols-3 md:px-10">
                <x-logo class="-ml-2 h-10 justify-self-start px-2 text-xl" />
                <x-search placeholder="Search" />
                <nav class="flex items-center justify-end gap-5 text-sm font-medium">
                    <button id="searchButton" class="md:hidden" aria-label="Search" @click="showSearch = true">
                        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <circle cx="10" cy="10" r="7" />
                            <path d="m15 15 6 6" />
                        </svg>
                    </button>
                    <inertia-link class="hover:underline" :href="route('login')">Log in</inertia-link>
                    <inertia-link class="rounded-md border border-gray-200 px-4 py-2 hover:bg-gray-50 dark:border-gray-700 dark:hover:bg-gray-800" :href="route('register')">
                        Sign up
                    </inertia-link>
                </nav>
            </div>
        </header>

        <main>
            <div class="mx-auto px-5 pb-14 pt-16 text-center md:pb-16 md:pt-24">
                <h1 class="font-semibold">
                    Python in your <span class="whitespace-nowrap">browser.<span class="caret" aria-hidden="true" /></span>
                </h1>
                <p class="mx-auto mt-5 max-w-lg text-lg leading-relaxed text-gray-600 dark:text-gray-400">
                    Write, run, and share Python code. Leave comments on any line, from any device. No setup required.
                </p>
                <inertia-link class="mt-8 inline-flex items-center gap-3 rounded-lg bg-gray-900 px-5 py-3 font-medium text-white transition hover:bg-gray-700 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                    :href="route('pen.show', { _query: { try: '' } })">
                    Open editor
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
                        <path d="M3 12h17m-7-7 7 7-7 7" />
                    </svg>
                </inertia-link>
            </div>
            <div class="preview px-4">
                <landing-demo class="mx-auto max-w-5xl" />
            </div>
        </main>

        <section class="wrap grid gap-9 py-16 md:grid-cols-3" aria-label="Editor features">
            <div v-for="feature in features" :key="feature.title">
                <h2 class="flex items-center gap-3 text-lg font-medium">
                    <svg width="24" height="24" fill="none" stroke="currentColor" stroke-width="2"
                        stroke-linejoin="round" stroke-linecap="round" viewBox="0 0 24 24" aria-hidden="true">
                        <path :d="feature.icon" />
                    </svg>
                    {{ feature.title }}
                </h2>
                <p class="mt-3 leading-relaxed text-gray-600 dark:text-gray-400">{{ feature.copy }}</p>
            </div>
        </section>

        <footer class="wrap flex flex-wrap justify-between gap-4 border-t border-gray-200 dark:border-gray-800 py-8 text-sm">
            <span>© Pytho by <a class="hover:underline" href="https://krafted.dev">Krafted</a></span>
            <div class="flex gap-5">
                <inertia-link class="hover:underline" :href="route('terms.show')">Terms</inertia-link>
                <inertia-link class="hover:underline" :href="route('privacy.show')">Privacy</inertia-link>
            </div>
        </footer>
        <x-preferences />
    </div>
</template>

<script setup>
import { provide, ref } from "vue";
import XLogo from "@/Components/Logo";
import LandingDemo from "@/Components/LandingDemo";
import XPreferences from "@/Components/Preferences";
import XSearch from "@/Components/Search";

defineProps(["appUrl", "errorBags", "errors", "jetstream", "socialstream", "user", "status", "head"]);
const showSearch = ref(false);
provide("showPreferences", ref(false));
provide("showSearch", showSearch);

const features = [
    {
        title: "Run Python anywhere",
        copy: "Start coding on a phone, tablet, or laptop. Python 3 runs locally in your browser with no installation.",
        icon: "m7 7-5 5 5 5m10-10 5 5-5 5M14 3l-4 18",
    },
    {
        title: "Review line by line",
        copy: "Select a few lines of code and add a comment so others can see exactly what you mean.",
        icon: "M3 4h18v13H9l-6 4V4Zm5 5h8m-8 4h5",
    },
    {
        title: "Share on your terms",
        copy: "Keep a project private, send a link to a friend, or make your code public for anyone to find.",
        icon: "M10 13a5 5 0 0 0 7 0l4-4a5 5 0 0 0-7-7l-2 2M14 11a5 5 0 0 0-7 0l-4 4a5 5 0 0 0 7 7l2-2",
    },
];
</script>

<style scoped>
.wrap {
    width: min(90%, 1024px);
    margin-inline: auto;
}
h1 {
    font-size: clamp(44px, 6vw, 76px);
    letter-spacing: -.055em;
    line-height: 1.1;
    text-wrap: balance;
}
.caret {
    display: inline-block;
    width: .045em;
    height: .95em;
    margin-left: .09em;
    vertical-align: -.12em;
    @apply bg-primary-500;
}
.preview::before {
    content: "";
    position: absolute;
    inset: -60px 0;
    background: radial-gradient(currentColor .75px, transparent 1px) center / 16px 16px;
    opacity: .13;
    mask-image: linear-gradient(transparent, black 30%, black 70%, transparent);
}
@media (max-width: 767px) {
    header :deep(#searchContainer) {
        inset-inline: 1rem;
        width: auto;
    }
}
</style>
