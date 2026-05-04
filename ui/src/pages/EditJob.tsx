import { useEffect, useState } from 'react';
import { useNavigate, useParams, Link } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import JobForm from '../components/JobForm';

export default function EditJob() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [initialData, setInitialData] = useState<any>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    fetch(`/api/v1/jobs/${id}`)
      .then(r => {
        if (!r.ok) throw new Error("HTTP error " + r.status);
        return r.json();
      })
      .then(data => {
        if (data && data.job) {
          setInitialData(data.job);
        } else {
          setError("Invalid data format received.");
        }
      })
      .catch(err => {
        console.error(err);
        setError("Failed to fetch job data.");
      });
  }, [id]);

  const handleSubmit = async (data: any) => {
    try {
      const res = await fetch(`/api/v1/jobs/${id}`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(data),
      });

      if (!res.ok) {
        throw new Error("HTTP error " + res.status);
      }

      // Redirect back to job detail
      navigate(`/jobs/${id}`);
    } catch (err) {
      console.error("Failed to update job:", err);
      alert("Failed to update job. Check console for details.");
    }
  };

  if (error) return <div className="text-muted">{error}</div>;
  if (!initialData) return <div className="text-muted">Loading job data...</div>;

  return (
    <div>
      <Link to={`/jobs/${id}`} className="text-muted flex-gap" style={{ fontSize: '0.875rem', marginBottom: '2rem', display: 'inline-flex' }}>
        <ArrowLeft size={16} /> Back to Job Detail
      </Link>
      
      <h1 style={{ marginBottom: '2rem' }}>Edit Job: {initialData.name}</h1>
      
      <JobForm initialData={initialData} onSubmit={handleSubmit} submitLabel="Save Changes" />
    </div>
  );
}
