import type { RequestHandler } from './$types';
import { counterClient } from '$lib/rpc';

export const POST: RequestHandler = async () => {
  try {
    const res = await counterClient.increment({});
    return new Response(JSON.stringify({ value: res.newValue }), {
      headers: { 'Content-Type': 'application/json' }
    });
  } catch (e: any) {
    return new Response(JSON.stringify({ error: e.message ?? 'unknown' }), {
      status: 500
    });
  }
};
