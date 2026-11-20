import { proxy } from '#lib/server/proxy.ts';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = (event) => proxy(event, `/api/characters/${event.params.id}`, 'GET');
export const PUT: RequestHandler = (event) => proxy(event, `/api/characters/${event.params.id}`, 'PUT');
