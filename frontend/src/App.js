import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router } from 'react-router-dom';
import FileManager from './pages/FileManager';
import SystemMonitor from './components/SystemMonitor';
import DockerMonitor from './components/DockerMonitor';
import './App.css';

function App() {
  const [currentTab, setCurrentTab] = useState('files'); // 'files' or 'monitor'
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [darkMode, setDarkMode] = useState(() => {
    const saved = localStorage.getItem('darkMode');
    return saved ? JSON.parse(saved) : false;
  });

  // 다크모드 저장 및 적용
  useEffect(() => {
    localStorage.setItem('darkMode', JSON.stringify(darkMode));
    if (darkMode) {
      document.body.classList.add('dark-mode');
    } else {
      document.body.classList.remove('dark-mode');
    }
  }, [darkMode]);

  return (
    <Router>
      <div className={`app ${darkMode ? 'dark' : ''}`}>
        <aside className={`app-sidebar ${sidebarCollapsed ? 'collapsed' : ''}`}>
          <div className="sidebar-header">
            <h1>🗄️ {!sidebarCollapsed && 'NAS Manager'}</h1>
          </div>
          <nav className="sidebar-nav">
            <button 
              className={`nav-button ${currentTab === 'files' ? 'active' : ''}`}
              onClick={() => setCurrentTab('files')}
              title="파일 관리"
            >
              <span className="nav-icon">📁</span>
              {!sidebarCollapsed && <span className="nav-label">파일 관리</span>}
            </button>
            <button 
              className={`nav-button ${currentTab === 'monitor' ? 'active' : ''}`}
              onClick={() => setCurrentTab('monitor')}
              title="리소스 모니터"
            >
              <span className="nav-icon">📊</span>
              {!sidebarCollapsed && <span className="nav-label">리소스 모니터</span>}
            </button>
            <button 
              className={`nav-button ${currentTab === 'docker' ? 'active' : ''}`}
              onClick={() => setCurrentTab('docker')}
              title="Docker 모니터"
            >
              <span className="nav-icon">🐳</span>
              {!sidebarCollapsed && <span className="nav-label">Docker 모니터</span>}
            </button>
          </nav>
          
          <div className="sidebar-footer">
            <button 
              className="nav-button"
              onClick={() => setDarkMode(!darkMode)}
              title={darkMode ? '라이트 모드' : '다크 모드'}
            >
              <span className="nav-icon">{darkMode ? '☀️' : '🌙'}</span>
              {!sidebarCollapsed && <span className="nav-label">{darkMode ? '라이트 모드' : '다크 모드'}</span>}
            </button>
            <button 
              className="nav-button toggle-btn"
              onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
              title={sidebarCollapsed ? '펼치기' : '접기'}
            >
              <span className="nav-icon">{sidebarCollapsed ? '▶' : '◀'}</span>
              {!sidebarCollapsed && <span className="nav-label">접기</span>}
            </button>
          </div>
        </aside>
        
        <main className={`app-main ${sidebarCollapsed ? 'expanded' : ''}`}>
          {currentTab === 'files' && <FileManager darkMode={darkMode} />}
          {currentTab === 'monitor' && <SystemMonitor darkMode={darkMode} />}
          {currentTab === 'docker' && <DockerMonitor darkMode={darkMode} />}
        </main>
      </div>
    </Router>
  );
}

export default App;
