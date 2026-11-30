import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import SwaggerParser from '@apidevtools/swagger-parser';
import openapiTS, { astToString } from 'openapi-typescript';

const dir = path.dirname(fileURLToPath(import.meta.url));
const source = path.join(dir, 'openapi.yaml');
await SwaggerParser.validate(source);
const output = astToString(await openapiTS(new URL('./openapi.yaml', import.meta.url)));
const target = path.resolve(dir, '../../frontend/src/types/generated/api.d.ts');
if (process.argv.includes('--check')) {
  if (await fs.readFile(target, 'utf8') !== output) {
    throw new Error('Generated API types differ. Run npm run generate in backend/api.');
  }
  console.log('PASS: OpenAPI validates and generated TypeScript contracts are synchronized.');
} else {
  await fs.mkdir(path.dirname(target), { recursive: true });
  await fs.writeFile(target, output);
  console.log('Generated frontend/src/types/generated/api.d.ts');
}
