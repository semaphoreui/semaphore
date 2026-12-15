/**
 * Client-side copy of db.ValidateInventoryPath (db/inventory_path.go): the file
 * of an inventory must be relative and stay inside its repository. The server
 * stays the authority; this only gives the answer before the form is saved.
 */

function isAbsolute(p) {
  return p.startsWith('/') || (p.length >= 2 && p[1] === ':');
}

function leadsOutside(p) {
  const stack = [];
  p.split('/').forEach((segment) => {
    if (segment === '' || segment === '.') {
      return;
    }
    if (segment === '..' && stack.length > 0 && stack[stack.length - 1] !== '..') {
      stack.pop();
      return;
    }
    stack.push(segment);
  });
  return stack[0] === '..';
}

/**
 * Splits an absolute path into the folder a local repository should point to
 * and the path left for the inventory. Returns null when there is no folder to
 * suggest: the file sits in a filesystem root or the path names no file.
 */
function splitAbsolute(file) {
  const i = Math.max(file.lastIndexOf('/'), file.lastIndexOf('\\'));
  if (i < 0) {
    return null;
  }

  const dir = file.slice(0, i);
  const name = file.slice(i + 1);
  if (name === '' || /^([a-zA-Z]:)?[\\/]*$/.test(dir)) {
    return null;
  }

  return { dir, file: name };
}

/**
 * @param {string|null|undefined} file
 * @returns {null|{reason: 'absolute'|'outside', dir?: string, file?: string}}
 *   null when the path is accepted. For an absolute path, dir and file are set
 *   when a repository folder can be suggested.
 */
export function checkInventoryPath(file) {
  if (file == null || file === '') {
    return null;
  }

  // Both the POSIX and the Windows reading are checked, as on the server.
  const readings = [file, file.replace(/\\/g, '/')];

  for (let i = 0; i < readings.length; i += 1) {
    if (isAbsolute(readings[i])) {
      return { reason: 'absolute', ...splitAbsolute(file) };
    }
    if (leadsOutside(readings[i])) {
      return { reason: 'outside' };
    }
  }

  return null;
}

export default checkInventoryPath;
