<template>
    <TooltipProvider :delay-duration="300">
        <Tooltip>
            <TooltipTrigger as-child>
                <slot />
            </TooltipTrigger>
            <TooltipContent side="bottom">
                <span class="inline-flex items-center gap-1.5">
                    <span>{{ label }}</span>
                    <kbd
                        v-if="shortcut"
                        class="inline-flex items-center rounded border border-gray-600 bg-gray-800 px-1 font-sans text-2xs leading-4 text-gray-100 dark:border-gray-300 dark:bg-gray-200 dark:text-gray-800"
                    >
                        <kbd>{{ isMac ? "⌘" : "⌃" }}</kbd>
                        <kbd>{{ shortcut }}</kbd>
                    </kbd>
                </span>
            </TooltipContent>
        </Tooltip>
    </TooltipProvider>
</template>

<script setup>
import { inject } from "vue";
import {
    Tooltip,
    TooltipContent,
    TooltipProvider,
    TooltipTrigger,
} from "@/Components/ui/tooltip";

defineProps({
    label: { type: String, required: true },
    // The key pressed with ⌘ (Mac) or ⌃ (elsewhere), if the button has a shortcut.
    shortcut: { type: String, default: null },
});

const isMac = inject("isMac");
</script>
