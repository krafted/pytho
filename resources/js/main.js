import './bootstrap'
import { createApp, h, onMounted, provide, readonly, ref, toRaw } from 'vue'
import { createInertiaApp, Link } from '@inertiajs/vue3'
import { createHead } from '@unhead/vue/client'
import { route as ziggyRoute } from 'ziggy-js'
import { Ziggy } from '@/ziggy'
import isMobile from 'is-mobile'
import DEFAULT_PREFERENCES, { nonEditorPreferences } from '@/Config/Preferences'
import useMedia from '@/Hooks/useMedia'
import { updateTheme } from '@/Utils/theme'

// The Go backend has no Ziggy, so route names resolve from a static copy of the old route list...
window.route = (name, params, absolute, config) =>
    ziggyRoute(name, params, absolute, config ?? { ...Ziggy, url: window.location.origin, port: null })

const pages = import.meta.glob('./Pages/**/*.vue')

createInertiaApp({
    resolve: async (name) => {
        const page = pages[`./Pages/${name}.vue`]
        if (!page) throw new Error(`Unknown page: ${name}`)
        return (await page()).default
    },
    progress: {
        delay: 250,
        color: '#eab308', // primary-500 (Tailwind yellow-500)
        includeCSS: true,
        showSpinner: false,
    },
    setup({ el, App, props, plugin }) {
        const app = createApp({
            setup() {
                const preferences = ref({ ...DEFAULT_PREFERENCES })
                const editor = ref(null)
                const isMac = ref(navigator.userAgent.indexOf('Mac') !== -1)
                const isMd = useMedia('(min-width: 768px)')
                const updatePreference = (key, value) => {
                    preferences.value[key] = value
                    localStorage.preferences = JSON.stringify(preferences.value)
                    if (!nonEditorPreferences.includes(key) && editor.value) editor.value.setOption(key, value)
                }

                onMounted(() => {
                    if (!localStorage.preferences) localStorage.preferences = JSON.stringify(DEFAULT_PREFERENCES)
                    else localStorage.preferences = JSON.stringify({ ...DEFAULT_PREFERENCES, ...JSON.parse(localStorage.preferences) })
                    preferences.value = JSON.parse(localStorage.preferences)
                    Object.keys(toRaw(preferences.value)).forEach(key => {
                        if (!nonEditorPreferences.includes(key) && editor.value) editor.value.setOption(key, preferences.value[key])
                    })
                })

                onMounted(() => preferences.value.theme && updateTheme(preferences.value.theme))

                provide('preferences', readonly(preferences))
                provide('editor', editor)
                provide('isMac', isMac)
                provide('isMd', isMd)
                provide('isMobile', isMobile())
                provide('updatePreference', updatePreference)
            },
            render: () => h(App, props),
        })

        app.mixin({ methods: { route } })
        app.component('InertiaLink', Link)
        app.use(createHead())
        app.use(plugin)
        app.mount(el)
    },
})
