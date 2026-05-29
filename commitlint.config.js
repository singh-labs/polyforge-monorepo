module.exports = {
  extends: ['@commitlint/config-conventional'],
  rules: {
    'scope-enum': [2, 'always', [
      'control-plane',
      'scheduler',
      'agent',
      'web-app',
      'ml-models',
      'api-automation',
      'ui-automation',
      'logmon',
      'dbutils',
      'infra',
      'ci',
      'deps',
      'release'
    ]],
  },
};
