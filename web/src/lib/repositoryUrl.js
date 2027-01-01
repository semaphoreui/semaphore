/**
 * Classifies repository URL/path the same way the Semaphore API expects:
 * Unix absolute (/...), Windows drive (D:/...), UNC (\\server\...), or Git URL.
 *
 * @param {string|null|undefined} url
 * @returns {'local'|'ssh'|'git'|'http'|'https'|'file'|null}
 */
export function getRepositoryUrlType(url) {
  if (url == null || url === '') {
    return null;
  }

  if (url.startsWith('/')) {
    return 'local';
  }

  // Windows UNC
  if (/^\\\\/.test(url)) {
    return 'local';
  }

  // Windows drive: D:\ D:/ D: D:\path
  if (/^[a-zA-Z]:/.test(url)) {
    return 'local';
  }

  const m = url.match(/^(\w+):\/\//);

  if (m == null) {
    return 'ssh';
  }

  // Schemes are case-insensitive, for the API too
  const scheme = m[1].toLowerCase();

  if (!['git', 'file', 'ssh', 'http', 'https'].includes(scheme)) {
    return null;
  }

  return scheme;
}

export function isLocalRepositoryPath(url) {
  return getRepositoryUrlType(url) === 'local';
}

/**
 * Tells whether the Semaphore server can ask the repository for its branches: false for a path,
 * also a relative one ("../ops"), which has the type ssh. The API refuses the same addresses.
 *
 * @param {string|null|undefined} url
 * @returns {boolean}
 */
export function isRemoteRepositoryUrl(url) {
  const type = getRepositoryUrlType(url);
  if (type !== 'ssh') {
    return ['git', 'http', 'https'].includes(type);
  }
  // host:path, with the colon before any slash; "ext::command" names a program
  return /^ssh:\/\//i.test(url)
    || /^[^:/\\]{2,}:(?!:)/.test(url)
    || /^[^:/\\]*\[[^/\\]*:/.test(url);
}
