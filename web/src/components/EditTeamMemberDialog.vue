<template>
  <EditDialog
    v-model="dialog"
    test-id="teamMemberDialog"
    help-doc="team-member"
    :save-button-text="(
      itemId === 'new'
        ? (invitesEnabled ? 'Invite' : 'Link')
        : $t('save')
    )"
    :title="$t('teamMember', { expr: itemId === 'new' ? $t('nnew') : $t('edit') })"
    @save="onSave"
  >
    <template v-slot:form="{ onSave, onError, needSave, needReset }">
      <TeamMemberForm
        :project-id="projectId"
        :item-id="itemId"
        @save="onSave"
        @error="onError"
        :need-save="needSave"
        :need-reset="needReset"
        :invites-enabled="invitesEnabled"
        :invite-type="inviteType"
        :roles="roles"
      />
    </template>
  </EditDialog>

</template>

<style lang="scss">
</style>

<script>
import EditDialog from '@/design-system/components/EditDialog.vue';
import TeamMemberForm from './TeamMemberForm.vue';

export default {
  components: {
    EditDialog,
    TeamMemberForm,
  },

  props: {
    modelValue: Boolean,
    projectId: Number,
    itemId: [String, Number],
    invitesEnabled: Boolean,
    inviteType: String,
    roles: Array,
  },

  emits: ['update:modelValue', 'save'],

  data() {
    return {
      dialog: false,
    };
  },

  watch: {
    async dialog(val) {
      this.$emit('update:modelValue', val);
    },

    async modelValue(val) {
      this.dialog = val;
    },
  },

  methods: {
    onSave(e) {
      this.$emit('save', e);
    },
  },
};
</script>
