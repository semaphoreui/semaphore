<template>
  <div
    data-testid="globalRoleAssign-root"
    :data-state="error
      ? 'error'
      : (!loaded || loading ? 'loading' : (assignments.length === 0 ? 'empty' : 'ready'))"
  >
    <v-alert
      :model-value="!!error"
      color="error"
      class="pb-2"
      data-testid="globalRoleAssign-error"
    >{{ error }}</v-alert>

    <v-alert
      v-if="loaded && availableRoles.length === 0 && assignments.length === 0"
      variant="tonal"
      density="compact"
      type="info"
      data-testid="globalRoleAssign-noRoles"
    >
      {{ $t('noGlobalRolesAvailable') }}
    </v-alert>

    <v-row class="align-center" v-if="availableRoles.length > 0">
      <v-col cols="12" sm="8">
        <v-select
          v-model="newRoleId"
          :items="availableRoles"
          item-value="id"
          item-title="name"
          :label="$t('globalRole')"
          variant="outlined"
          density="compact"
          hide-details
          :disabled="loading"
          data-testid="global-role-select"
        />
      </v-col>
      <v-col cols="12" sm="4">
        <v-btn
          block
          color="primary"
          :disabled="!newRoleId || loading"
          :loading="loading"
          @click="assign()"
          data-testid="globalRoleAssign-assign"
        >
          {{ $t('assignGlobalRole') }}
        </v-btn>
      </v-col>
    </v-row>

    <v-list
      v-if="assignments.length > 0"
      class="px-0 GlobalRoleAssign__list"
      data-testid="globalRoleAssign-list"
    >
      <v-list-item
        v-for="assignment in assignments"
        :key="assignment.id"
        class="px-0"
        data-testid="globalRoleAssign-item"
      >
        <v-list-item-title
          data-testid="globalRoleAssign-itemName"
        >{{ assignment.role_name }}</v-list-item-title>
        <TemplatePermissionsChips
          class="pt-1"
          scope="global"
          :permissions="assignment.global_permissions || 0"
          data-testid="globalRoleAssign-itemPermissions"
        />
        <template v-slot:append>
          <IconButton
            icon="mdi-delete"
            :label="$t('removeGlobalRole', { role: assignment.role_name })"
            :disabled="loading"
            @click="remove(assignment)"
            data-testid="globalRoleAssign-itemRemove"
          />
        </template>
      </v-list-item>
    </v-list>
    <v-alert
      v-else-if="availableRoles.length > 0"
      variant="tonal"
      density="compact"
      type="info"
      class="mt-4"
      data-testid="globalRoleAssign-noAssignments"
    >
      {{ $t('noGlobalRolesAssigned') }}
    </v-alert>

    <v-list-subheader
      class="px-0 mt-4"
      data-testid="globalRoleAssign-effectiveTitle"
    >{{ $t('effectiveGlobalPermissions') }}</v-list-subheader>
    <v-list
      density="compact"
      class="px-0 GlobalRoleAssign__list"
      data-testid="globalRoleAssign-effective"
    >
      <v-list-item
        v-for="decision in effective.decisions || []"
        :key="decision.permission"
        class="px-0"
        :data-testid="`globalRoleAssign-effective-${decision.permission}`"
      >
        <template v-slot:prepend>
          <v-icon
            :color="decision.allowed ? 'success' : 'grey'"
            :data-testid="decision.allowed
              ? 'globalRoleAssign-effectiveIcon-allowed'
              : 'globalRoleAssign-effectiveIcon-denied'"
          >
            {{ decision.allowed ? 'mdi-check-circle' : 'mdi-minus-circle-outline' }}
          </v-icon>
        </template>
        <v-list-item-title
          data-testid="globalRoleAssign-effectiveName"
        >{{ permissionTitle(decision.permission) }}</v-list-item-title>
        <v-list-item-subtitle
          data-testid="globalRoleAssign-effectiveSource"
        >{{ provenance(decision) }}</v-list-item-subtitle>
      </v-list-item>
    </v-list>
  </div>
</template>

<style lang="scss" scoped>
// Items of Vuetify 2 (`.v-list-item__content`): the text 12 px from the item edges, 8 px in a
// dense list, the title 2 px above what follows it; so the held role is 73 px high and an
// effective permission 50 px (Vuetify 4: 48 and 40, the text centred).
.GlobalRoleAssign__list > .v-list-item {
  > :deep(.v-list-item__content) {
    padding-block: 12px;

    > .v-list-item-title:not(:last-child) {
      margin-bottom: 2px;
    }
  }

  // The icon in front of an item stays at the top, 8 px down (`.v-list-item__icon`).
  > :deep(.v-list-item__prepend) {
    align-self: flex-start;
  }

  &.v-list-item--density-compact > :deep(.v-list-item__content) {
    padding-block: 8px;

    // The dense title and subtitle (`.v-list--dense .v-list-item .v-list-item__subtitle`): 16 px
    // lines, the subtitle 13 px medium in the secondary text colour.
    > .v-list-item-title {
      line-height: 1rem;
    }

    > .v-list-item-subtitle {
      font-size: .8125rem;
      font-weight: 500;
      line-height: 1rem;
      opacity: 1;
      color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
    }
  }
}
</style>

<script>
import axios from 'axios';
import { getErrorMessage } from '@/lib/error';
import { ROLE_PERMISSIONS } from '@/lib/constants';
import TemplatePermissionsChips from '@/components/TemplatePermissionsChips.vue';
import IconButton from '@/design-system/components/IconButton.vue';

/**
 * The global roles a user holds and what they add up to. Needs the signed-in user to hold
 * "Can manage global roles": every request below is behind that permission.
 */
export default {
  components: { TemplatePermissionsChips, IconButton },

  props: {
    userId: [Number, String],
  },

  data() {
    return {
      roles: [],
      catalog: [],
      assignments: [],
      effective: { permissions: 0, decisions: [] },
      newRoleId: null,
      loading: false,
      loaded: false,
      error: null,
    };
  },

  computed: {
    /** Global roles the user does not hold yet. */
    availableRoles() {
      const held = new Set(this.assignments.map((assignment) => assignment.role_id));
      return this.roles.filter((role) => !held.has(role.id));
    },
  },

  watch: {
    async userId() {
      await this.load();
    },
  },

  async created() {
    await this.load();
  },

  methods: {
    async get(url) {
      return (await axios({ method: 'get', url, responseType: 'json' })).data || [];
    },

    async load() {
      this.error = null;
      this.loading = true;
      try {
        [this.roles, this.catalog] = await Promise.all([
          this.get('/api/global-roles'),
          this.get('/api/global-roles/permissions'),
        ]);
        await this.loadUser();
      } catch (err) {
        this.error = getErrorMessage(err);
      } finally {
        this.loading = false;
        this.loaded = true;
      }
    },

    async loadUser() {
      [this.assignments, this.effective] = await Promise.all([
        this.get(`/api/users/${this.userId}/global-roles`),
        this.get(`/api/users/${this.userId}/global-permissions`),
      ]);
    },

    async assign() {
      if (!this.newRoleId) {
        return;
      }
      await this.change(() => axios({
        method: 'post',
        url: `/api/users/${this.userId}/global-roles`,
        responseType: 'json',
        data: { role_id: this.newRoleId },
      }));
      this.newRoleId = null;
    },

    async remove(assignment) {
      await this.change(() => axios({
        method: 'delete',
        url: `/api/users/${this.userId}/global-roles/${assignment.id}`,
        responseType: 'json',
      }));
    },

    async change(request) {
      this.error = null;
      this.loading = true;
      try {
        await request();
        await this.loadUser();
      } catch (err) {
        this.error = getErrorMessage(err);
      } finally {
        this.loading = false;
      }
    },

    permissionTitle(permissionId) {
      const definition = this.catalog.find((entry) => entry.id === permissionId);
      const known = definition && ROLE_PERMISSIONS.global.find(
        (entry) => entry.permission === definition.permission,
      );
      if (known) {
        return this.$t(known.label);
      }
      return definition ? definition.description : permissionId;
    },

    provenance(decision) {
      if (!decision.allowed) {
        return this.$t('notGranted');
      }
      if (decision.role_id) {
        return this.$t('grantedByRole', { role: decision.role_name });
      }
      return this.$t('grantedByAdministrator');
    },
  },
};
</script>
