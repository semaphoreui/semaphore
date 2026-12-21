<template>
  <!-- `mandatory` without "force": a group that forces a value selects its first tab when it is
       mounted, and the slider then slides from the first tab to the tab of the page. -->
  <v-tabs v-model="tab" mandatory>
    <v-tab
      v-for="item in tabs"
      :key="item.to"
      :value="item.to"
      :to="item.to"
      :exact="item.exact"
      :data-testid="item.testId"
    >{{ item.title }}</v-tab>
  </v-tabs>
</template>
<script>
/**
 * Tabs that switch between separate pages: every tab is a link, and every page draws its own
 * copy of the tabs.
 *
 * Vuetify animates the slider from the tab that was selected to the one that is, inside one
 * `v-tabs`. A page that has just been opened holds a new `v-tabs` with no selection to start
 * from, so here the model starts at the tab of the page the user came from
 * (`$route.meta.fromPath`, see router/previousPath.js); the link of the current page then
 * selects its own tab, and the slider moves between the two as if the tabs had stayed in place.
 */
export default {
  props: {
    // { to, title, testId, exact }: `to` is a path and doubles as the value of the tab.
    tabs: {
      type: Array,
      required: true,
    },
  },

  data() {
    return {
      tab: this.getInitialTab(),
    };
  },

  methods: {
    getInitialTab() {
      // `$route` is absent when the tabs are mounted without a router.
      const route = this.$route;
      if (!route) {
        return undefined;
      }

      const has = (path) => path != null && this.tabs.some((item) => item.to === path);

      const fromPath = route.meta?.fromPath;
      if (fromPath != null) {
        // Used once: tabs that are drawn again on the same page do not repeat the move.
        delete route.meta.fromPath;
      }

      if (has(fromPath)) {
        return fromPath;
      }

      return has(route.path) ? route.path : undefined;
    },
  },
};
</script>
