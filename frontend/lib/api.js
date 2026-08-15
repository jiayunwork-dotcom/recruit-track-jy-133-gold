import axios from 'axios';

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL || '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  },
  (error) => Promise.reject(error)
);

api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const message = error.response?.data?.error || error.message || '请求失败';
    if (error.response?.status === 401 && typeof window !== 'undefined') {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      if (window.location.pathname !== '/login') {
        window.location.href = '/login';
      }
    }
    return Promise.reject(new Error(message));
  }
);

export const authApi = {
  login: (data) => api.post('/auth/login', data),
  register: (data) => api.post('/auth/register', data),
  getCurrentUser: () => api.get('/auth/me'),
  getUsers: (params) => api.get('/auth/users', { params }),
  updateUser: (id, data) => api.put(`/auth/users/${id}`, data),
  resetPassword: (id) => api.post(`/auth/users/${id}/reset-password`),
  getProfile: () => api.get('/auth/profile'),
  changePassword: (data) => api.post('/auth/profile/change-password', data),
};

export const userStorage = {
  setToken: (token) => localStorage.setItem('token', token),
  getToken: () => localStorage.getItem('token'),
  clearToken: () => localStorage.removeItem('token'),
  setUser: (user) => localStorage.setItem('user', JSON.stringify(user)),
  getUser: () => {
    const user = localStorage.getItem('user');
    return user ? JSON.parse(user) : null;
  },
  clearUser: () => localStorage.removeItem('user'),
  clearAll: () => {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
  },
  isAuthenticated: () => !!localStorage.getItem('token'),
};

export const positionApi = {
  list: (params) => api.get('/positions', { params }),
  get: (id) => api.get(`/positions/${id}`),
  create: (data) => api.post('/positions', data),
  update: (id, data) => api.put(`/positions/${id}`, data),
  updateStatus: (id, status) => api.patch(`/positions/${id}/status`, { status }),
  copy: (id) => api.post(`/positions/${id}/copy`),
  delete: (id) => api.delete(`/positions/${id}`),
  getChangeLogs: (id) => api.get(`/positions/${id}/change-logs`),
  getPipelineStages: (id) => api.get(`/positions/${id}/pipeline-stages`),
  updatePipelineStages: (id, data) => api.put(`/positions/${id}/pipeline-stages`, data),
};

export const candidateApi = {
  list: (params) => api.get('/candidates', { params }),
  get: (id) => api.get(`/candidates/${id}`),
  getDetail: (id) => api.get(`/candidates/${id}/detail`),
  create: (data) => api.post('/candidates', data),
  update: (id, data) => api.put(`/candidates/${id}`, data),
  delete: (id) => api.delete(`/candidates/${id}`),
  associate: (id, positionId) => api.post(`/candidates/${id}/associate`, { positionId }),
  getPositions: (id) => api.get(`/candidates/${id}/positions`),
  import: (data) => api.post('/candidates/import', data),
  getTags: () => api.get('/candidates/tags'),
  createTag: (data) => api.post('/candidates/tags', data),
  deleteTag: (id) => api.delete(`/candidates/tags/${id}`),
};

export const pipelineApi = {
  list: (params) => api.get('/pipeline', { params }),
  advance: (id, data) => api.post(`/pipeline/${id}/advance`, data),
  getBoard: (positionId) => api.get(`/pipeline/${positionId}/board`),
};

export const interviewApi = {
  list: (params) => api.get('/interviews', { params }),
  create: (data) => api.post('/interviews', data),
  get: (id) => api.get(`/interviews/${id}`),
  cancel: (id) => api.delete(`/interviews/${id}`),
  submitEvaluation: (id, data) => api.post(`/interviews/${id}/evaluate`, data),
  getEvaluations: (id) => api.get(`/interviews/${id}/evaluations`),
};

export const offerApi = {
  list: (params) => api.get('/offers', { params }),
  create: (data) => api.post('/offers', data),
  approve: (id, data) => api.post(`/offers/${id}/approve`, data),
  resubmit: (id, data) => api.post(`/offers/${id}/resubmit`, data),
};

export const statsApi = {
  dashboard: () => api.get('/stats/dashboard'),
  funnel: (positionId) => api.get('/stats/funnel', { params: { positionId } }),
  cycleTime: (department) => api.get('/stats/cycle-time', { params: { department } }),
  sourceEffectiveness: () => api.get('/stats/source-effectiveness'),
  interviewerWorkload: () => api.get('/stats/interviewer-workload'),
  urgentWarnings: () => api.get('/stats/urgent-warnings'),
};

export default api;
