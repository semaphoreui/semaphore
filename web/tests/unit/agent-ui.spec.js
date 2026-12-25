import './setup';
import { expect } from 'chai';
import Inventory from '@/views/project/Inventory.vue';
import TemplateForm from '@/components/TemplateForm.vue';
import EditTemplateDialog from '@/components/EditTemplateDialog.vue';
import { APP_FIELDS, MCP_INVENTORY } from '@/lib/constants';

describe('Inventory.vue inventory kinds', () => {
  const kinds = (activeAppIds) => Inventory.computed.kinds.call({ appsMixin: { activeAppIds } });

  it('offers the MCP inventory once an agent app is active', () => {
    expect(kinds(['ansible', 'bash'])).to.deep.equal(['ansible']);
    expect(kinds(['ansible', 'claude'])).to.deep.equal(['ansible', 'mcp']);
    expect(kinds(['codex'])).to.deep.equal(['ansible', 'mcp']);
  });

  it('offers a workspace of the active apps that have them, before the MCP inventory', () => {
    expect(kinds(['ansible', 'terraform'])).to.deep.equal(['ansible', 'terraform']);
    expect(kinds(['claude', 'tofu', 'terraform', 'terragrunt']))
      .to.deep.equal(['ansible', 'terraform', 'tofu', 'mcp']);
  });

  it('edits an mcp inventory as its own kind', () => {
    expect(Inventory.methods.getAppByType('mcp')).to.equal('mcp');
    expect(Inventory.methods.getAppByType('static')).to.equal('ansible');
    expect(Inventory.methods.getAppByType('terraform-workspace')).to.equal('terraform');
  });

  it('names the MCP kind with its own icon and title', () => {
    const page = { getAppIcon: (app) => `icon:${app}`, getAppColor: (app) => `color:${app}` };

    expect(Inventory.methods.kindIcon.call(page, 'mcp')).to.equal(MCP_INVENTORY.icon);
    expect(Inventory.methods.kindColor.call(page, 'mcp')).to.equal(undefined);
    expect(Inventory.methods.kindTitle.call(page, 'mcp')).to.equal('MCP Inventory');
    expect(Inventory.methods.kindIcon.call(page, 'ansible')).to.equal('icon:ansible');
    expect(Inventory.methods.kindTitle.call(page, 'ansible')).to.equal('Ansible Inventory');
  });
});

describe('TemplateForm.vue agent block', () => {
  it('gives the agent apps a block of their own', () => {
    ['claude', 'codex', 'ansible', '', 'terraform', 'tofu'].forEach((app) => {
      expect(TemplateForm.computed.needAppBlock.call({ app }), app).to.equal(true);
    });
    ['bash', 'python', 'powershell', 'terragrunt', 'pulumi'].forEach((app) => {
      expect(TemplateForm.computed.needAppBlock.call({ app }), app).to.equal(false);
    });
  });

  it('opens the agent templates in the wide editor, as Ansible and Terraform', () => {
    const width = (itemApp) => EditTemplateDialog.computed.dialogWidth.call({ itemApp });

    ['claude', 'codex', 'ansible', 'terraform', 'tofu', ''].forEach((app) => {
      expect(width(app), app).to.equal(1200);
    });
    ['bash', 'python', 'powershell', 'terragrunt', 'pulumi'].forEach((app) => {
      expect(width(app), app).to.equal(800);
    });
  });

  // loadRelativeData over a form that answers the key request with keys of every type.
  async function loadKeys(props) {
    const loaded = [];
    const ctx = {
      canRead: true,
      isNew: true,
      itemId: 'new',
      item: {},
      loadProjectResources: async (name) => {
        loaded.push(name);
        return name === 'keys' ? [
          { id: 1, name: 'none', type: 'none' },
          { id: 2, name: 'llm key', type: 'string' },
          { id: 3, name: 'ssh', type: 'ssh' },
        ] : [];
      },
      loadProjectEndpoint: async () => [],
      ...props,
    };
    await TemplateForm.methods.loadRelativeData.call(ctx);
    return {
      asked: loaded.includes('keys'),
      offered: TemplateForm.computed.agentApiKeys.call(ctx).map((key) => key.id),
    };
  }

  it('offers the string secrets of the project as the API key of an agent', async () => {
    expect(await loadKeys({ app: 'claude' })).to.deep.equal({ asked: true, offered: [2] });
    expect(await loadKeys({ app: 'codex' })).to.deep.equal({ asked: true, offered: [2] });
  });

  it('asks for no keys without need or without read', async () => {
    expect(await loadKeys({ app: 'ansible' })).to.deep.equal({ asked: false, offered: [] });
    expect(await loadKeys({ app: 'claude', canRead: false })).to.deep.equal({ asked: false, offered: [] });
  });

  it('has the API key field in the agent apps only', () => {
    ['claude', 'codex'].forEach((app) => {
      expect(APP_FIELDS[app].harness_key, app).to.deep.equal({ label: 'agentApiKey' });
    });
    ['', 'ansible', 'terraform', 'tofu', 'terragrunt', 'pulumi'].forEach((app) => {
      expect(APP_FIELDS[app].harness_key, app).to.equal(undefined);
    });
  });

  it('keeps the loader height of the apps with a block', () => {
    const height = (app, taskType) => TemplateForm.computed.loaderHeight.call({
      taskType,
      needAppBlock: TemplateForm.computed.needAppBlock.call({ app }),
    });

    expect([height('ansible'), height('bash')]).to.deep.equal([564, 514]);
    expect([height('claude', 'build'), height('codex', 'deploy')]).to.deep.equal([626, 676]);
  });
});
