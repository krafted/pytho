<template>
    <l-settings>
        <div
            v-if="
                page.props.jetstream.canUpdatePassword &&
                page.props.socialstream.hasPassword
            "
        >
            <update-password-form />

            <f-section-border />
        </div>

        <div v-else>
            <set-password-form class="mt-6 sm:mt-0" />

            <f-section-border />
        </div>

        <div
            v-if="
                page.props.jetstream.canManageTwoFactorAuthentication &&
                page.props.socialstream.hasPassword
            "
        >
            <two-factor-authentication-form class="mt-6 sm:mt-0" />
        </div>
    </l-settings>
</template>

<script>
import FSectionBorder from "@/Components/Form/SectionBorder";
import LSettings from "@/Layouts/Settings";
import SetPasswordForm from "./SetPasswordForm";
import TwoFactorAuthenticationForm from "./TwoFactorAuthenticationForm";
import UpdatePasswordForm from "./UpdatePasswordForm";
import { usePage } from "@inertiajs/vue3";
import { useHead } from "@unhead/vue";

export default {
    components: {
        FSectionBorder,
        LSettings,
        SetPasswordForm,
        TwoFactorAuthenticationForm,
        UpdatePasswordForm,
    },
    setup() {
        const page = usePage();

        useHead({ title: "Security Settings — Pytho" });

        return { page };
    },
};
</script>
