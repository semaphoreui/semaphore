import { expect } from 'chai';
import {
  isValidMcpServerName,
  isValidMcpServerUrl,
  mcpServerRows,
  mcpServersRequest,
  newMcpServerRow,
} from '@/lib/mcp';
import {
  AGENT_APPS, APP_FIELDS, APP_INVENTORY_TYPES, MCP_INVENTORY,
} from '@/lib/constants';

describe('lib/mcp', () => {
  describe('isValidMcpServerName', () => {
    [
      ['github', true],
      ['my_docs-2', true],
      ['a'.repeat(64), true],
      ['', false],
      ['a'.repeat(65), false],
      ['with space', false],
      ['dot.name', false],
      ['quote"', false],
      ['имя', false],
      [undefined, false],
    ].forEach(([name, valid]) => {
      it(`${valid ? 'accepts' : 'rejects'} ${JSON.stringify(name)}`, () => {
        expect(isValidMcpServerName(name)).to.equal(valid);
      });
    });
  });

  describe('isValidMcpServerUrl', () => {
    [
      ['https://mcp.example.com/mcp', true],
      ['http://localhost:8765/mcp', true],
      ['https://user:pass@mcp.example.com/', false],
      ['https://token@mcp.example.com/', false],
      ['ftp://mcp.example.com/', false],
      ['file:///etc/passwd', false],
      // eslint-disable-next-line no-script-url
      ['javascript:alert(1)', false],
      ['mcp.example.com', false],
      ['', false],
    ].forEach(([url, valid]) => {
      it(`${valid ? 'accepts' : 'rejects'} ${JSON.stringify(url)}`, () => {
        expect(isValidMcpServerUrl(url)).to.equal(valid);
      });
    });
  });

  it('turns the servers of the API into rows with the secret of the token', () => {
    const rows = mcpServerRows([
      {
        id: 5, inventory_id: 2, name: 'github', url: 'https://a', enabled: false, token_key_id: 11,
      },
      {
        id: 6, inventory_id: 2, name: 'docs', url: 'https://b', enabled: true, token_key_id: null,
      },
    ]);

    expect(rows).to.deep.equal([
      {
        key: 1, id: 5, name: 'github', url: 'https://a', enabled: false, tokenKeyId: 11,
      },
      {
        key: 2, id: 6, name: 'docs', url: 'https://b', enabled: true, tokenKeyId: null,
      },
    ]);
    expect(mcpServerRows(undefined)).to.deep.equal([]);
  });

  it('starts a new row enabled and empty', () => {
    expect(newMcpServerRow(9)).to.deep.equal({
      key: 9, id: null, name: '', url: '', enabled: true, tokenKeyId: null,
    });
  });

  it('builds the mcp_servers of a request', () => {
    const request = mcpServersRequest([
      {
        id: 5, name: 'github', url: 'https://a', enabled: true, tokenKeyId: 11,
      },
      {
        // A cleared select may leave undefined: null must still reach the server.
        id: 6, name: 'docs', url: 'https://b', enabled: false, tokenKeyId: undefined,
      },
      {
        id: null, name: 'new', url: 'https://c', enabled: true, tokenKeyId: 12,
      },
    ]);

    expect(request).to.deep.equal([
      {
        id: 5, name: 'github', url: 'https://a', enabled: true, token_key_id: 11,
      },
      {
        id: 6, name: 'docs', url: 'https://b', enabled: false, token_key_id: null,
      },
      {
        name: 'new', url: 'https://c', enabled: true, token_key_id: 12,
      },
    ]);
  });

  it('gives the agent apps only the mcp inventory (db.TemplateApp.InventoryTypes)', () => {
    expect(AGENT_APPS).to.deep.equal(['claude', 'codex']);
    AGENT_APPS.forEach((app) => {
      expect(APP_INVENTORY_TYPES[app]).to.deep.equal([MCP_INVENTORY.type]);
      expect(APP_FIELDS[app].prompt).to.not.equal(undefined);
      expect(APP_FIELDS[app].allow_override_prompt).to.not.equal(undefined);
      expect(APP_FIELDS[app].inventory.optional).to.equal(true);
      expect(APP_FIELDS[app].playbook.directories).to.equal(true);
      expect(APP_FIELDS[app].vault).to.equal(undefined);
      expect(APP_FIELDS[app].allow_override_inventory).to.equal(undefined);
    });
    expect(APP_INVENTORY_TYPES.ansible).to.not.include(MCP_INVENTORY.type);
  });
});
