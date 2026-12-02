import type { App } from 'vue';
import { vPermission } from './permission';

export const setupDirectives = (app: App) => {
  app.directive('permission', vPermission);
};

export * from './permission';
