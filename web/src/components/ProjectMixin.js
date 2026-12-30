import axios from 'axios';
import EventBus from '@/event-bus';

export default {
  props: {
    projectId: Number,
  },

  computed: {
    // The edition of this build: Pro features are compiled in only when the build type is `pro_*`.
    isPro() {
      return (process.env.VUE_APP_BUILD_TYPE || '').startsWith('pro_');
    },
  },

  methods: {
    async loadEndpoint(endpoint, opts) {
      return (
        await axios({
          method: 'get',
          url: endpoint,
          responseType: 'json',
          ...opts,
        })
      ).data;
    },

    upgradeToPro(feature) {
      EventBus.$emit('i-subscription', { feature });
    },

    async loadProjectEndpoint(endpoint, opts) {
      return this.loadEndpoint(`/api/project/${this.projectId}${endpoint}`, opts);
    },

    async loadProjectResources(name) {
      return this.loadProjectEndpoint(`/${name}`);
    },

    async loadProjectResource(name, id) {
      return this.loadProjectEndpoint(`/${name}/${id}`);
    },
  },
};
