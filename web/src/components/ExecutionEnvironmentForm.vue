<template>
  <v-form
    ref="form"
    v-model="formValid"
    v-if="item != null && keys != null"
    data-testid="executionEnvironment-form"
    :data-state="formSaving ? 'loading' : (formError ? 'error' : 'ready')"
  >
    <v-alert
      :model-value="!!formError"
      color="error"
      class="pb-2"
      data-testid="executionEnvironment-error"
    >{{ formError }}</v-alert>

    <v-text-field
      v-model.trim="item.name"
      :label="$t('name')"
      :rules="[(v) => !!v || $t('name_required')]"
      required
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="executionEnvironment-name"
    ></v-text-field>

    <v-text-field
      v-model.trim="item.description"
      :label="$t('description')"
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      data-testid="executionEnvironment-description"
    ></v-text-field>

    <v-text-field
      v-model.trim="item.image"
      :label="$t('executionEnvironment_image')"
      :hint="$t('executionEnvironment_imageHint')"
      persistent-hint
      :rules="[
        (v) => !!v || $t('executionEnvironment_imageRequired'),
        (v) => isImageReference(v) || $t('executionEnvironment_imageInvalid'),
      ]"
      required
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      class="mb-3"
      data-testid="executionEnvironment-image"
    ></v-text-field>

    <v-alert
      v-if="tagMissing"
      type="warning"
      variant="tonal"
      density="compact"
      class="mb-5 text-body-small"
      data-testid="executionEnvironment-latestWarning"
    >{{ $t('executionEnvironment_imageLatest') }}</v-alert>

    <v-select
      v-model="item.pull_policy"
      :label="$t('executionEnvironment_pullPolicy')"
      :items="pullPolicies"
      :hint="$t(`${pullPolicyKey(item.pull_policy)}Hint`)"
      persistent-hint
      :disabled="formSaving"
      variant="outlined"
      density="compact"
      class="mb-3"
      data-testid="executionEnvironment-pullPolicy"
    ></v-select>

    <v-alert
      v-if="isGlobal"
      type="info"
      variant="tonal"
      density="compact"
      class="mb-4 text-body-small"
      data-testid="executionEnvironment-globalInfo"
    >{{ $t('executionEnvironment_registryGlobal') }}</v-alert>

    <template v-else>
      <v-autocomplete
        v-model="item.registry_key_id"
        :label="$t('executionEnvironment_registryKey')"
        :items="registryKeys"
        item-value="id"
        item-title="name"
        :hint="$t('executionEnvironment_registryKeyHint', { registry })"
        persistent-hint
        clearable
        :disabled="formSaving"
        variant="outlined"
        density="compact"
        class="mb-3"
        data-testid="executionEnvironment-registryKeyId"
        @update:model-value="onKeyChosen"
      ></v-autocomplete>

      <v-alert
        v-if="keyReset"
        type="warning"
        variant="tonal"
        density="compact"
        class="mb-4 text-body-small"
        data-testid="executionEnvironment-registryKeyReset"
      >{{ $t('executionEnvironment_registryKeyReset', { registry }) }}</v-alert>
    </template>
  </v-form>
</template>
<script>
import ItemFormBase from '@/components/ItemFormBase';
import {
  PULL_POLICIES, imageRegistry, isImageReference, isImageTagMissing, pullPolicyKey,
} from '@/lib/executionEnvironments';

/**
 * Without `projectId` it is the form of a global environment.
 */
export default {
  mixins: [ItemFormBase],

  data() {
    return {
      keys: null,
      // The credential the user has chosen (or has saved before) and the registry it was chosen
      // for. It goes only to that registry, so it is dropped while the image names another one.
      chosenKeyId: null,
      chosenRegistry: null,
    };
  },

  computed: {
    isGlobal() {
      return this.projectId == null;
    },

    registryKeys() {
      return this.keys.filter((key) => key.type === 'login_password');
    },

    registry() {
      return imageRegistry(this.item?.image);
    },

    keyReset() {
      return this.chosenKeyId != null && this.registry !== this.chosenRegistry;
    },

    tagMissing() {
      return isImageReference(this.item.image) && isImageTagMissing(this.item.image);
    },

    pullPolicies() {
      return [null, ...PULL_POLICIES].map((value) => ({
        value, title: this.$t(pullPolicyKey(value)),
      }));
    },
  },

  watch: {
    registry() {
      if (this.item != null && this.chosenKeyId != null) {
        this.item.registry_key_id = this.keyReset ? null : this.chosenKeyId;
      }
    },
  },

  methods: {
    isImageReference,
    pullPolicyKey,

    onKeyChosen(id) {
      this.chosenKeyId = id ?? null;
      this.chosenRegistry = this.registry;
    },

    getNewItem() {
      return {
        name: '', description: '', image: '', pull_policy: null, registry_key_id: null,
      };
    },

    async beforeLoadData() {
      this.keys = this.isGlobal ? [] : await this.loadProjectResources('keys');
    },

    afterLoadData() {
      this.onKeyChosen(this.item.registry_key_id);
    },

    getItemsUrl() {
      return this.isGlobal
        ? '/api/execution_environments'
        : `/api/project/${this.projectId}/execution_environments`;
    },

    getSingleItemUrl() {
      return `${this.getItemsUrl()}/${this.itemId}`;
    },
  },
};
</script>
