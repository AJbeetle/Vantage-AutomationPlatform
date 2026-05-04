import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import { Activity } from 'lucide-react';
import JobsList from './pages/JobsList';
import JobDetail from './pages/JobDetail';
import RunDetail from './pages/RunDetail';
import CreateJob from './pages/CreateJob';
import EditJob from './pages/EditJob';

function App() {
  return (
    <Router>
      <div className="app-container">
        <nav className="navbar">
          <Link to="/" className="navbar-brand">
            <Activity size={24} color="var(--primary)" />
            Automation Platform
          </Link>
        </nav>

        <main className="main-content">
          <Routes>
            <Route path="/" element={<JobsList />} />
            <Route path="/jobs/new" element={<CreateJob />} />
            <Route path="/jobs/:id" element={<JobDetail />} />
            <Route path="/jobs/:id/edit" element={<EditJob />} />
            <Route path="/runs/:id" element={<RunDetail />} />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;
