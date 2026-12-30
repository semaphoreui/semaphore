import './setup';
import { expect } from 'chai';
import WorkflowEditor from '@/views/project/WorkflowEditor.vue';

function problems(nodes) {
  return WorkflowEditor.computed.problems.call({
    item: { name: 'release', nodes, edges: [] },
    templates: [],
    $t: (k) => k,
  });
}

describe('WorkflowEditor.vue — problems', () => {
  it('refuses a sync node without an inventory', () => {
    expect(problems([{ id: 1, kind: 'inventory_sync' }])).to.deep.equal([
      { text: 'workflowErrorInventorySyncNeedsInventory', nodeId: 1 },
    ]);
  });

  it('accepts a sync node with an inventory', () => {
    expect(problems([{ id: 1, kind: 'inventory_sync', inventory_id: 5 }])).to.deep.equal([]);
  });
});

describe('WorkflowEditor.vue — mounted', () => {
  it('loads the workflow for a member who cannot read inventories', async () => {
    const editor = {
      sideCollapsed: false,
      loaded: false,
      setNavMini() {},
      async loadProjectResources(name) {
        if (name === 'inventory') {
          throw new Error('Request failed with status code 403');
        }
        return [{ id: 1 }];
      },
      async loadData() {
        this.loaded = true;
      },
    };

    await WorkflowEditor.mounted.call(editor);
    WorkflowEditor.beforeUnmount.call(editor);

    expect(editor.loaded).to.equal(true);
    expect(editor.inventories).to.deep.equal([]);
  });
});
