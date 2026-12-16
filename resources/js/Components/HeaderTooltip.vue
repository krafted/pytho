<template>
    <TooltipProvider :delay-duration="300">
        <Tooltip>
            <TooltipTrigger as-child>
                <slot />
            </TooltipTrigger>
            <TooltipContent side="bottom">
                {{ label }}
            </TooltipContent>
        </Tooltip>
    </TooltipProvider>
</template>

<script setup>
import {
    Tooltip,
    TooltipContent,
    TooltipProvider,
    TooltipTrigger,
} from "@/Components/ui/tooltip";

defineProps({
    label: { type: String, required: true },
});
</script>
