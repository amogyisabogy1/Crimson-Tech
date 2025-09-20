import { createPromiseClient } from '@connectrpc/connect';
import { createGrpcTransport } from '@connectrpc/connect-node';
import { Counter } from '../gen/counter/v1/counter_connect';
import { BACKEND_URL } from './config';

const transport = createGrpcTransport({ baseUrl: BACKEND_URL });
export const counterClient = createPromiseClient(Counter, transport);
