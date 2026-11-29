import http from 'k6/http';
import { sleep } from 'k6';

const userCount = 200

export const options = {
  discardResponseBodies: true,
  scenarios: {
    contacts: {
      executor: 'constant-vus',
      vus: userCount,
      duration: '30s',
    },
  },
};

export default function () {
  http.get('http://localhost:8080/work');
}