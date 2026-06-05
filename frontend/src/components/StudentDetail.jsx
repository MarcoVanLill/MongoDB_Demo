function StudentDetail({ isLoading, student }) {
  return (
    <section className="panel">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">Read One</p>
          <h2>Student detail</h2>
        </div>
      </div>

      {isLoading ? (
        <div className="empty-state">
          <p>Loading student detail...</p>
        </div>
      ) : !student ? (
        <div className="empty-state">
          <p>Select a student from the list to demonstrate `GET /students/:id`.</p>
        </div>
      ) : (
        <div className="detail-grid">
          <div className="detail-item">
            <span>Full Name</span>
            <strong>
              {student.firstName} {student.lastName}
            </strong>
          </div>
          <div className="detail-item">
            <span>Student Number</span>
            <strong>{student.studentNumber}</strong>
          </div>
          <div className="detail-item">
            <span>Email</span>
            <strong>{student.email}</strong>
          </div>
          <div className="detail-item">
            <span>Course</span>
            <strong>{student.course}</strong>
          </div>
          <div className="detail-item">
            <span>Year Level</span>
            <strong>{student.yearLevel}</strong>
          </div>
          <div className="detail-item">
            <span>Mongo ID</span>
            <strong>{student.id}</strong>
          </div>
        </div>
      )}
    </section>
  );
}

export default StudentDetail;

