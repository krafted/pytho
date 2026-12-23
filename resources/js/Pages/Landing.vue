<template>
    <div class="landing">
        <div class="sky">
            <header class="wrap flex items-center justify-between gap-5 pt-safe-top">
                <inertia-link href="/" class="brand flex items-center gap-2">
                    <img src="/images/snake.png" width="42" height="42" alt="" />
                    Pytho
                </inertia-link>
                <x-search
                    additional-classes="bg-white/60 border-slate-900/10 dark:bg-gray-800 dark:border-gray-700"
                    placeholder="Search Pytho"
                />
                <nav class="flex items-center gap-4 sm:gap-7 font-semibold">
                    <button id="searchButton" class="md:hidden" aria-label="Search" @click="showSearch = true">
                        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <circle cx="10" cy="10" r="7" />
                            <path d="m15 15 6 6" />
                        </svg>
                    </button>
                    <inertia-link class="hover:underline" :href="route('login')">Log in</inertia-link>
                    <inertia-link class="signup" :href="route('register')">Sign up</inertia-link>
                </nav>
            </header>

            <main class="wrap grid items-center gap-10 lg:grid-cols-2">
                <div>
                    <h1>Python in<br />your browser<span>.</span></h1>
                    <p class="intro">
                        Run Python, share your code, and leave
                        comments on any line. No setup needed.
                    </p>
                    <div class="flex flex-wrap items-center gap-x-7 gap-y-4 font-semibold">
                        <inertia-link class="start" :href="route('pen.show', { _query: { try: '' } })">
                            Open editor
                            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                                <path d="M3 12h17m-7-7 7 7-7 7" />
                            </svg>
                        </inertia-link>
                        <inertia-link class="underline underline-offset-4 hover:no-underline" :href="route('register')">
                            Sign up free
                        </inertia-link>
                    </div>
                </div>
                <landing-demo />
            </main>
        </div>

        <section class="wrap grid gap-9 py-16 md:grid-cols-3" aria-label="Editor features">
            <div v-for="feature in features" :key="feature.title">
                <h2 class="flex items-center gap-3 text-xl font-bold">
                    <svg width="24" height="24" fill="none" stroke="currentColor" stroke-width="2"
                        stroke-linejoin="round" stroke-linecap="round" viewBox="0 0 24 24" aria-hidden="true">
                        <path :d="feature.icon" />
                    </svg>
                    {{ feature.title }}
                </h2>
                <p class="mt-3 leading-relaxed opacity-80">{{ feature.copy }}</p>
            </div>
        </section>

        <footer class="wrap flex flex-wrap justify-between gap-4 border-t border-current/20 py-8 text-sm">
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
.landing {
    --ink: #102b38;
    color: var(--ink);
    background: #fcfcf5;
}
.sky {
    background: linear-gradient(#d4f1ff, #ecfbff 55%, #fff5c9);
    padding-bottom: clamp(185px, 19vw, 380px);
}
.sky::before {
    content: "";
    position: absolute;
    inset: 0;
    background: url(/images/valley.png) center bottom / min(100%, 2000px) auto no-repeat;
}
.sky::before, .brand img { image-rendering: pixelated; }
.wrap {
    width: min(88%, 1160px);
    margin-inline: auto;
}
header { min-height: 100px; }
.brand {
    font: 800 32px/1 Arial, sans-serif;
    letter-spacing: -1.7px;
}
header :deep(#searchContainer) { margin-left: auto; max-width: 260px; }
.signup, .start {
    display: inline-flex;
    align-items: center;
    gap: 18px;
    border: 2px solid #102b38;
    border-radius: 9px;
    transition: transform .15s;
}
.signup { background: #102b38; color: white; padding: 8px 19px; }
.start {
    background: #ffcf38;
    color: #102b38;
    box-shadow: 0 4px #102b38;
    font-size: 18px;
    padding: 14px 23px;
}
.signup:hover, .start:hover { transform: translateY(-2px); }
main { padding-block: clamp(46px, 5vw, 90px) 20px; }
h1 {
    font: 800 clamp(56px, 6.5vw, 88px)/.99 Arial, sans-serif;
    letter-spacing: -.075em;
}
h1 span { color: #168574; }
.intro {
    max-width: 425px;
    font-size: clamp(18px, 1.5vw, 21px);
    line-height: 1.55;
    margin: 25px 0 32px;
}
:global(.dark .landing) { background: #10232e; color: #ecfbff; }
:global(.dark .landing .sky) { background: linear-gradient(#10232e, #183a54 65%, #a68397); }
:global(.dark .landing .sky::before) { filter: brightness(.65) hue-rotate(20deg); }
:global(.dark .landing .signup) { border-color: #93c5cd; }
@media (max-width: 1023px) {
    main { max-width: 580px; padding-top: 30px; }
    h1 { font-size: clamp(42px, 12.5vw, 84px); }
    .sky::before { background-size: max(100%, 830px) auto; }
}
@media (max-width: 767px) {
    header { min-height: 78px; font-size: 14px; }
    header :deep(#searchContainer) { max-width: none; }
    .sky::before { background-position: 61% bottom; }
    header :deep(input) { background: #fff; color: var(--ink); }
    .brand { font-size: 25px; gap: 4px; }
    .brand img { width: 32px; }
    .signup { padding: 6px 10px; }
    .start { padding: 12px 16px; font-size: 16px; }
    .intro { margin: 20px 0 24px; }
}
</style>
