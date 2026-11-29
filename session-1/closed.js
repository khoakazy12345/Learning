import http from 'k6/http';
import { sleep } from 'k6';

const userCount = 1

export const options = {
  summaryTrendStats: ['avg', 'med', 'max', 'p(95)', 'p(99)'],
  discardResponseBodies: true,
  scenarios: {
    contacts: {
      executor: 'constant-vus',
      vus: userCount,
      duration: '10s',
    },
  },
};

export default function () {
  http.get('http://localhost:8080/work');
}