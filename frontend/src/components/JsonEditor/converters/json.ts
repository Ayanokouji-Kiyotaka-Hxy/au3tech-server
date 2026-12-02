import type { FormatConverter } from '../types';

export const jsonConverter: FormatConverter = {
  id: 'json',
  name: 'JSON',
  extensions: ['json'],
  mimeType: 'application/json',
  canParse: true,
  canStringify: true,
  parse(text) {
    return JSON.parse(text);
  },
  stringify(value, opts) {
    return JSON.stringify(value, null, opts?.indent ?? 2);
  },
};
