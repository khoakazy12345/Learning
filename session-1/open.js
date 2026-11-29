import http from 'k6/http';

export const options = {
  summaryTrendStats: ['avg', 'med', 'max', 'p(95)', 'p(99)'],
  discardResponseBodies: true,
  scenarios: {
    contacts: {
      executor: 'constant-arrival-rate',
      duration: '10s',
      rate: 500,
      timeUnit: '1s',
      preAllocatedVUs: 50,
      maxVUs: 1000,
    },
  },
};

export default function () {
   http.get('http://localhost:8080/work');
}