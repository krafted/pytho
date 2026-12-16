<template>
    <l-settings>
        <div v-if="page.props.socialstream.show">
            <connected-accounts-form />
        </div>
    </l-settings>
</template>

<script>
import ConnectedAccountsForm from "./ConnectedAccountsForm";
import LSettings from "@/Layouts/Settings";
import { usePage } from "@inertiajs/vue3";
import { useHead } from "@unhead/vue";

export default {
    components: {
        ConnectedAccountsForm,
        LSettings,
    },
    setup() {
        const page = usePage();

        useHead({ title: "Social Settings — Pytho" });

        return { page };
    },
};
</script>
