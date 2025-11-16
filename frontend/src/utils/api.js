import axios from 'axios';

const API_URL = process.env.REACT_APP_API_URL || '/api';

const api = axios.create({
  baseURL: API_URL,
  timeout: 30000,
});

// 파일 목록 조회
export const fetchFiles = async (path = '/') => {
  const response = await api.get('/files', { params: { path } });
  return response.data;
};

// 파일 다운로드
export const downloadFile = (path) => {
  window.open(`${API_URL}/files/download?path=${encodeURIComponent(path)}`, '_blank');
};

// 파일 업로드
export const uploadFile = async (file, path = '/') => {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('path', path);

  const response = await api.post('/files/upload', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  });
  return response.data;
};

// 파일/폴더 삭제
export const deleteFile = async (path) => {
  const response = await api.delete('/files', { params: { path } });
  return response.data;
};

// 파일/폴더 이동
export const moveFile = async (source, destination) => {
  const response = await api.post('/files/move', { source, destination });
  return response.data;
};

// 파일/폴더 복사
export const copyFile = async (source, destination) => {
  const response = await api.post('/files/copy', { source, destination });
  return response.data;
};

// 파일/폴더 이름 변경
export const renameFile = async (path, newName) => {
  const response = await api.post('/files/rename', { path, newName });
  return response.data;
};

// 새 폴더 생성
export const createDirectory = async (path, name) => {
  const response = await api.post('/files/mkdir', { path, name });
  return response.data;
};

// 썸네일 가져오기
export const getThumbnailUrl = (path) => {
  return `${API_URL}/files/thumbnail?path=${encodeURIComponent(path)}`;
};

// 시스템 통계 조회
export const fetchSystemStats = async () => {
  const response = await api.get('/system/stats');
  return response.data;
};

export default api;
