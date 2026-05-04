import { useNavigate, Link } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import JobForm from '../components/JobForm';

export default function CreateJob() {
  const navigate = useNavigate();

  const handleSubmit = async (data: any) => {
    try {
      const res = await fetch('/api/v1/jobs', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(data),
      });

      if (!res.ok) {
        throw new Error("HTTP error " + res.status);
      }

      const json = await res.json();
      // Redirect to the newly created job
      navigate(`/jobs/${json.id}`);
    } catch (err) {
      console.error("Failed to create job:", err);
      alert("Failed to create job. Check console for details.");
    }
  };

  return (
    <div>
      <Link to="/" className="text-muted flex-gap" style={{ fontSize: '0.875rem', marginBottom: '2rem', display: 'inline-flex' }}>
        <ArrowLeft size={16} /> Back to Jobs
      </Link>
      
      <h1 style={{ marginBottom: '2rem' }}>Create New Job</h1>
      
      <JobForm onSubmit={handleSubmit} submitLabel="Create Job" />
    </div>
  );
}
