import { expect } from 'chai';
import { checkInventoryPath } from '@/lib/inventoryPath';

describe('checkInventoryPath', () => {
  // The same cases as TestValidateInventoryPath in db/inventory_path_test.go.
  const accepted = [
    ['file in a directory', 'inventories/prod/hosts'],
    ['dot-dot staying inside', 'inventories/test/../prod'],
    ['empty value', ''],
    ['null', null],
    ['undefined', undefined],
  ];

  accepted.forEach(([name, file]) => {
    it(`accepts ${name}`, () => {
      expect(checkInventoryPath(file)).to.equal(null);
    });
  });

  const rejected = [
    ['absolute path', '/etc/semaphore/hosts', 'absolute'],
    ['parent escape', '../../../../etc/semaphore/hosts', 'outside'],
    ['hidden parent escape', 'inventories/../../hosts', 'outside'],
    ['windows absolute path', 'c:\\ansible\\hosts', 'absolute'],
    ['windows parent escape', '..\\hosts', 'outside'],
    ['backslash kept by the server', 'dir\\sub/../../hosts', 'outside'],
    ['UNC path', '\\\\server\\share\\hosts', 'absolute'],
    ['bare parent', '..', 'outside'],
  ];

  rejected.forEach(([name, file, reason]) => {
    it(`rejects ${name}`, () => {
      expect(checkInventoryPath(file).reason).to.equal(reason);
    });
  });

  it('suggests the folder and the file of a POSIX absolute path', () => {
    expect(checkInventoryPath('/etc/ansible/hosts')).to.deep.equal({
      reason: 'absolute',
      dir: '/etc/ansible',
      file: 'hosts',
    });
  });

  it('suggests the folder and the file of a Windows absolute path', () => {
    expect(checkInventoryPath('c:\\ansible\\hosts')).to.deep.equal({
      reason: 'absolute',
      dir: 'c:\\ansible',
      file: 'hosts',
    });
  });

  const noSuggestion = [
    ['a file in the POSIX root', '/hosts'],
    ['a file in a drive root', 'c:\\hosts'],
    ['a drive-relative file', 'c:hosts'],
    ['a path that names no file', '/etc/ansible/'],
  ];

  noSuggestion.forEach(([name, file]) => {
    it(`suggests no folder for ${name}`, () => {
      expect(checkInventoryPath(file)).to.deep.equal({ reason: 'absolute' });
    });
  });
});
