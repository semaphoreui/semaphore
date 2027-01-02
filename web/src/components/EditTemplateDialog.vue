<template>
  <EditDialog
    confirm-escape
    v-if="isAppsLoaded"
    :max-width="dialogWidth"
    v-model="dialog"
    :test-id="testId"
    help-doc="template"
    :save-button-text="itemId === 'new' ? $t('create') : $t('save')"
    :icon="getAppIcon(itemApp)"
    :icon-color="getAppColor(itemApp)"
    :title="
      (itemId === 'new' ? $t('newTemplate') : $t('editTemplate')) +
      ' \'' +
      getAppTitle(itemApp) +
      '\''
    "
    @save="onSave"
    :content-class="`EditTemplateDialog EditTemplateDialog--${id}`"
  >
    <template v-slot:form="{ onSave, onError, needSave, needReset }">
      <TemplateForm
        :project-id="projectId"
        :item-id="itemId"
        @save="onSave"
        @error="onError"
        :need-save="needSave"
        :need-reset="needReset"
        :source-item-id="sourceItemId"
        :app="itemApp"
        :features="features"
        :task-type="taskType"
        :jwt="jwt"
        :galaxy="galaxy"
        :can-read="canRead"
      />
    </template>
  </EditDialog>
</template>

<style lang="scss"></style>

<script>
import { APPS_WITH_OPTIONS_COLUMN } from '@/lib/constants';
import EditDialog from '@/design-system/components/EditDialog.vue';
import TemplateForm from './TemplateForm.vue';
import AppsMixin from './AppsMixin';

export default {
  components: {
    TemplateForm,
    EditDialog,
  },

  mixins: [AppsMixin],

  props: {
    modelValue: Boolean,
    itemApp: String,
    projectId: Number,
    itemId: [String, Number],
    sourceItemId: Number,
    features: Object,
    taskType: String,
    jwt: Object,
    galaxy: Object,
    canRead: {
      type: Boolean,
      default: true,
    },
    // Builds data-testid of the dialog card only, no behaviour.
    testId: { type: String, default: 'templateDialog' },
  },

  emits: ['update:modelValue', 'save'],

  data() {
    return {
      id: Math.round(Math.random() * 1000000),
      dialog: false,
    };
  },

  computed: {
    // Three columns (TemplateForm.needAppBlock) need the wide editor.
    dialogWidth() {
      if (APPS_WITH_OPTIONS_COLUMN.includes(this.itemApp)) {
        return 1200;
      }

      return 800;
    },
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
