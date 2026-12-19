<template>
  <!-- The page of a Terraform or OpenTofu workspace under the header of InventoryView (64 px
    and the line under it): its aliases and its state history. The Inventory page and the
    Workspaces tab of a template lead here from the name of a workspace -->
  <div
    class="pt-8"
    style="background: var(--highlighted-card-bg-color); min-height: calc(100vh - 65px);"
    data-testid="inventoryState-page"
  >
    <div
      class="px-4 py-3 CenterToScreen"
      style="max-width: 1000px; margin: auto;"
    >
      <v-card data-testid="inventoryState-card">
        <TerraformWorkspaceState
          :project-id="projectId"
          :inventory-id="inventoryId"
          :features="features"
          :is-admin="isAdmin"
        />
      </v-card>
    </div>
  </div>
</template>
<script>
import PageMixin from '@/components/PageMixin';
import TerraformWorkspaceState from '@/components/TerraformWorkspaceState.vue';

export default {
  mixins: [PageMixin],

  components: { TerraformWorkspaceState },

  props: {
    projectId: Number,
    inventoryId: Number,
    // Only an administrator can activate a subscription; anyone else is sent to one.
    isAdmin: Boolean,
  },
};
</script>
