// Webhook authorization methods of endpoints and integration groups, as the API names them.

/** Methods whose secret is read from a request header named by `auth_header`. */
export const HEADER_AUTH_METHODS = ['token', 'hmac', 'hmac-sha512'];

/**
 * Select items, with titles from `t`, a translate function. HMAC keeps its name in every
 * language.
 */
export function authMethods(t) {
  return [
    { id: '', title: t('none') },
    { id: 'github', title: t('integrationGitHubWebhooks') },
    { id: 'bitbucket', title: t('integrationBitbucketWebhooks') },
    { id: 'token', title: t('mcpToken') },
    { id: 'hmac', title: 'HMAC' },
    { id: 'hmac-sha512', title: 'HMAC (SHA-512)' },
    { id: 'basic', title: t('integrationBasicAuth') },
  ];
}

export function authMethodTitle(method, t) {
  const found = authMethods(t).find((m) => m.id === (method || ''));
  return found ? found.title : method;
}

// Token and HMAC-style methods verify one secret string, so a String key or
// a login/password key fits; BasicAuth also needs a login, so only the latter.
export function allowedSecretKeyTypes(method) {
  return method === 'basic' ? ['login_password'] : ['login_password', 'string'];
}
