<template>
  <div class="WorkflowNodeProperties" data-testid="workflowNodeProps-panel">
    <div class="WorkflowNodeProperties__header">
      <span
        class="WorkflowNodeProperties__tile"
        :class="`WorkflowNodeProperties__tile--${kind}`"
        :data-testid="`workflowNodeProps-tile-${kind}`"
      >
        <v-icon :color="tileColor">{{ icon }}</v-icon>
      </span>
      <div class="WorkflowNodeProperties__heading">
        <div
          class="text-label-large text-truncate"
          data-testid="workflowNodeProps-heading"
        >{{ heading }}</div>
        <div
          class="text-body-small text-medium-emphasis"
          data-testid="workflowNodeProps-nodeId"
        >{{ $t('workflowNodeId') }} #{{ node.id }}</div>
      </div>
      <IconButton
        :label="$t('close')"
        size="small"
        @click="$emit('close')"
        data-testid="workflowNodeProps-close"
      >
        <v-icon size="small">mdi-close</v-icon>
      </IconButton>
    </div>

    <v-divider />

    <div class="WorkflowNodeProperties__fields pa-4">
      <v-textarea
        v-if="kind === 'note'"
        v-model="node.note"
        :label="$t('workflowNoteText')"
        :placeholder="$t('workflowNotePlaceholder')"
        :disabled="!canManage"
        variant="outlined"
        density="compact"
        auto-grow
        rows="4"
        hide-details="auto"
        @update:model-value="emitChange"
        data-testid="workflowNodeProps-note"
      />

      <template v-else>
        <v-text-field
          v-model="node.name"
          :label="$t('name')"
          :disabled="!canManage"
          maxlength="255"
          variant="outlined"
          density="compact"
          hide-details="auto"
          class="mb-5"
          @update:model-value="emitChange"
          data-testid="workflowNodeProps-name"
        />

        <v-autocomplete
          v-if="kind === 'task'"
          v-model="node.template_id"
          :items="templates"
          item-value="id"
          item-title="name"
          :label="$t('taskTemplate')"
          :disabled="!canManage"
          variant="outlined"
          density="compact"
          hide-details="auto"
          class="mb-5"
          @update:model-value="onTemplateChanged"
          :menu-props="{ contentClass: 'WorkflowNodeProperties__menu' }"
          data-testid="workflowNodeProps-templateId"
        />

        <Callout
            v-if="kind === 'task' && template"
            :key="`task-params-${node.id}-${node.template_id}`"
        >
          <TaskParamsForm
              :template="template"
              v-model="node.task_params"
              :workflow-vars="workflowVars"
              :survey-inputs="bindings"
              @update:model-value="emitChange"
              @bind="setBinding"
              @unbind="setBinding($event, null)"
              data-testid="workflowNodeProps-taskParams"
          />
        </Callout>

        <template v-if="kind === 'approval'">
          <v-text-field
            v-model.number="node.approval_timeout"
            type="number"
            min="1"
            :label="$t('workflowApprovalTimeout')"
            :disabled="!canManage"
            variant="outlined"
            density="compact"
            hide-details="auto"
            class="mb-5"
            @update:model-value="emitChange"
            data-testid="workflowNodeProps-approvalTimeout"
          />
          <v-text-field
            v-model="node.approval_message"
            :label="$t('workflowApprovalMessage')"
            :disabled="!canManage"
            variant="outlined"
            density="compact"
            hide-details="auto"
            class="mb-5"
            @update:model-value="emitChange"
            data-testid="workflowNodeProps-approvalMessage"
          />
        </template>

        <v-text-field
          v-if="kind === 'delay'"
          v-model.number="node.delay_seconds"
          type="number"
          min="1"
          :label="$t('workflowDelaySeconds')"
          :hint="$t('workflowDelayHint')"
          persistent-hint
          :disabled="!canManage"
          variant="outlined"
          density="compact"
          hide-details="auto"
          class="mb-5"
          @update:model-value="emitChange"
          data-testid="workflowNodeProps-delaySeconds"
        />

        <v-autocomplete
          v-if="kind === 'inventory_sync'"
          v-model="node.inventory_id"
          :items="managedInventories"
          item-value="id"
          item-title="name"
          :label="$t('inventory')"
          :disabled="!canManage"
          variant="outlined"
          density="compact"
          hide-details="auto"
          class="mb-5"
          @update:model-value="emitChange"
          :menu-props="{ contentClass: 'WorkflowNodeProperties__menu' }"
          data-testid="workflowNodeProps-inventoryId"
        />

        <div class="WorkflowNodeProperties__convergence">
          <div
            class="text-body-small text-medium-emphasis mb-1"
            data-testid="workflowNodeProps-convergenceLabel"
          >{{ $t('workflowConvergence') }}</div>
          <v-btn-toggle
            :model-value="convergenceMode"
            mandatory
            divided
            variant="outlined"
            color="primary"
            :disabled="!canManage"
            class="WorkflowNodeProperties__convergenceToggle"
            @update:model-value="setConvergenceMode"
            data-testid="workflowNodeProps-convergenceMode"
          >
            <v-btn
              v-for="option in convergenceOptions"
              :key="option.value"
              :value="option.value"
              size="small"
              :prepend-icon="option.icon"
              :data-testid="`workflowNodeProps-convergenceMode-${option.value}`"
            ><span class="text-truncate">{{ option.text }}</span></v-btn>
          </v-btn-toggle>
          <div
            class="text-body-small text-medium-emphasis mt-2"
            data-testid="workflowNodeProps-convergenceHint"
          >{{ convergenceHint }}</div>
        </div>
      </template>
    </div>

    <v-divider />

    <div class="pa-4">
      <v-btn
        variant="outlined"
        size="small"
        block
        color="error"
        class="WorkflowNodeProperties__delete"
        :disabled="!canManage"
        @click="$emit('delete')"
        data-testid="workflowNodeProps-delete"
      >
        <v-icon start size="small">mdi-delete-outline</v-icon>
        {{ $t('workflowToolbarDelete') }}
      </v-btn>
    </div>
  </div>
</template>

<script>
import TaskParamsForm from '@/components/TaskParamsForm.vue';
import { APP_ICONS } from '@/lib/constants';
import Callout from '@/design-system/components/Callout.vue';
import IconButton from '@/design-system/components/IconButton.vue';

// Right-hand panel of the editor. `modelValue` is the editor's working copy of the
// node; the fields edit it in place and every change emits `update:modelValue` so the
// canvas can repaint the card.
export default {
  components: { Callout, TaskParamsForm, IconButton },

  props: {
    modelValue: { type: Object, required: true },
    templates: { type: Array, default: () => [] },
    inventories: { type: Array, default: () => [] },
    canManage: { type: Boolean, default: false },
    // The workflow's own survey (WorkflowTemplate.survey_vars): the values a
    // task node may be bound to through node.survey_inputs.
    surveyVars: { type: Array, default: () => [] },
  },

  emits: ['close', 'delete', 'update:modelValue'],

  data() {
    return {
      node: this.modelValue,
    };
  },

  watch: {
    modelValue(v) {
      this.node = v;
    },
  },

  computed: {
    kind() {
      return this.node.kind || 'task';
    },
    template() {
      if (!this.node.template_id) return null;
      return this.templates.find((t) => t.id === this.node.template_id) || null;
    },
    managedInventories() {
      return this.inventories.filter((i) => i.type === 'managed');
    },
    inventory() {
      return this.inventories.find((i) => i.id === this.node.inventory_id) || null;
    },
    icon() {
      if (this.kind === 'approval') return 'mdi-account-check';
      if (this.kind === 'delay') return 'mdi-timer-outline';
      if (this.kind === 'inventory_sync') return 'mdi-sync';
      if (this.kind === 'note') return 'mdi-note-text-outline';
      const app = this.template ? this.template.app : null;
      return (app && APP_ICONS[app] && APP_ICONS[app].icon) || 'mdi-cog';
    },
    tileColor() {
      if (this.kind === 'approval') return '#ab47bc';
      if (this.kind === 'delay') return '#ff9800';
      if (this.kind === 'inventory_sync') return '#26a69a';
      return null;
    },
    heading() {
      if (this.kind === 'task') {
        return this.template ? this.template.name : this.$t('workflowNodeKindTask');
      }
      if (this.kind === 'inventory_sync' && this.inventory) return this.inventory.name;
      return this.kindOptions.concat(this.noteOption).find((o) => o.value === this.kind).text;
    },
    kindOptions() {
      return [
        { value: 'task', text: this.$t('workflowNodeKindTask') },
        { value: 'approval', text: this.$t('workflowNodeKindApproval') },
        { value: 'delay', text: this.$t('workflowNodeKindDelay') },
        { value: 'inventory_sync', text: this.$t('workflowNodeKindInventorySync') },
      ];
    },
    noteOption() {
      return [{ value: 'note', text: this.$t('workflowNodeKindNote') }];
    },
    convergenceOptions() {
      return [
        {
          value: 'all',
          icon: 'mdi-check-all',
          text: this.$t('workflowConvergenceAll'),
          hint: this.$t('workflowConvergenceAllHint'),
        },
        {
          value: 'any',
          icon: 'mdi-check',
          text: this.$t('workflowConvergenceAny'),
          hint: this.$t('workflowConvergenceAnyHint'),
        },
      ];
    },
    // A node saved without a mode converges on all parents (the backend default).
    convergenceMode() {
      return this.node.convergence_mode || 'all';
    },
    convergenceHint() {
      return this.convergenceOptions.find((o) => o.value === this.convergenceMode).hint;
    },
    // Workflow variables a survey field of the node may be bound to. A secret
    // is never offered: the run keeps its values in clear.
    workflowVars() {
      return (this.surveyVars || []).filter((v) => v.type !== 'secret');
    },
    bindings() {
      return Array.isArray(this.node.survey_inputs) ? this.node.survey_inputs : [];
    },
  },

  methods: {
    emitChange() {
      this.$emit('update:modelValue', this.node);
    },
    setConvergenceMode(mode) {
      this.node.convergence_mode = mode;
      this.emitChange();
    },
    boundVar(name) {
      const b = this.bindings.find((x) => x.var === name);
      return b ? b.workflow_var : null;
    },
    // Writes node.survey_inputs as [{ var, workflow_var }]; an empty list
    // leaves the node without the field, the shape the API returns. Called
    // by the form's `bind` (name, workflow var) and `unbind` (name, null).
    setBinding(name, workflowVar) {
      const rest = this.bindings.filter((b) => b.var !== name);
      const list = workflowVar ? [...rest, { var: name, workflow_var: workflowVar }] : rest;
      if (list.length > 0) {
        this.node.survey_inputs = list;
      } else {
        delete this.node.survey_inputs;
      }
      this.emitChange();
    },
    // Bindings name variables of the old template; none of them is known to
    // carry over, so a new template starts without bindings.
    onTemplateChanged() {
      delete this.node.survey_inputs;
      this.emitChange();
    },
  },
};
</script>

<style lang="scss">
.WorkflowNodeProperties {
  display: flex;
  flex-direction: column;
  height: 100%;

  &__header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 12px 12px 16px;
  }

  &__tile {
    flex: 0 0 36px;
    width: 36px;
    height: 36px;
    border-radius: 9px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: rgba(127, 127, 127, 0.12);

    &--approval {
      background: rgba(171, 71, 188, 0.14);
    }

    &--delay {
      background: rgba(255, 152, 0, 0.16);
    }

    &--inventory_sync {
      background: rgba(38, 166, 154, 0.16);
    }

    &--note {
      background: rgba(230, 216, 115, 0.35);
    }
  }

  &__heading {
    flex: 1 1 auto;
    min-width: 0;
  }

  &__fields {
    flex: 1 1 auto;
    overflow-y: auto;
  }

  &__params {
    background: rgba(133, 133, 133, 0.06) !important;
  }

  // The convergence switch: as wide as the fields above it and as high as a compact field, the
  // two options sharing the width by the length of their text. The names are written as they
  // are, not in the spaced capitals of a button: the longer translations fit the panel only so,
  // and a name that still does not fit is cut with an ellipsis.
  &__convergenceToggle.v-btn-group {
    display: flex;
    width: 100%;
    height: 40px;
    overflow: hidden;

    > .v-btn {
      flex: 1 1 auto;
      min-width: 0;
      height: 100%;
      padding: 0 8px;
      letter-spacing: normal;
      text-transform: none;
    }

    .v-btn__content {
      min-width: 0;
    }
  }

  // `<v-icon left small>` of Vuetify 2 in the Delete button: a 16 px glyph in an 18 px box, 4 px
  // out to the left and 8 px to the text.
  &__delete.v-btn .v-icon--start {
    --v-icon-size-multiplier: 1;
    width: 18px;
    height: 18px;
    margin-inline: -4px 8px;
  }
}

// The selected option of a menu as Vuetify 2 showed it on opening: active and highlighted
// (`.v-list-item--highlighted`, the list index of `v-menu` starts at the active item), the pressed
// overlay (.16), not the activated one (.12).
.WorkflowNodeProperties__menu .v-list-item--active > .v-list-item__overlay {
  opacity: calc(var(--v-pressed-opacity) * var(--v-theme-overlay-multiplier));
}

// The icon of a task or note tile has no colour of its own: the icon colour of Vuetify 2
// (`.theme--light.v-icon`: .54, white in the dark theme), not the text colour.
.v-theme--light .WorkflowNodeProperties__tile > .v-icon {
  color: rgba(0, 0, 0, .54);
}

.v-theme--dark .WorkflowNodeProperties__tile > .v-icon {
  color: #fff;
}
</style>
