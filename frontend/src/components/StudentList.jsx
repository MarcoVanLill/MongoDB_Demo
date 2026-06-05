function StudentList({
  isLoading,
  onDelete,
  onEdit,
  onRefresh,
  onSelect,
  selectedStudentId,
  students,
}) {
  return (
    <section className="panel">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">Read</p>
          <h2>Student records</h2>
        </div>
        <button className="secondary-button" onClick={onRefresh} type="button">
          Refresh
        </button>
      </div>

      {isLoading ? (
        <div className="empty-state">
          <p>Loading student collection...</p>
        </div>
      ) : students.length === 0 ? (
        <div className="empty-state">
          <p>No students yet. Create one to start the demo.</p>
        </div>
      ) : (
        <div className="student-list">
          {students.map((student) => {
            const isSelected = selectedStudentId === student.id;

            return (
              <article
                className={`student-card ${isSelected ? "selected" : ""}`}
                key={student.id}
              >
                <button
                  className="student-card-button"
                  onClick={() => onSelect(student.id)}
                  type="button"
                >
                  <div>
                    <p className="student-name">
                      {student.firstName} {student.lastName}
                    </p>
                    <p className="student-meta">
                      {student.studentNumber} • {student.course}
                    </p>
                  </div>
                  <span className="year-badge">Year {student.yearLevel}</span>
                </button>

                <div className="card-actions">
                  <button
                    className="secondary-button"
                    onClick={() => onEdit(student)}
                    type="button"
                  >
                    Edit
                  </button>
                  <button
                    className="danger-button"
                    onClick={() => onDelete(student.id)}
                    type="button"
                  >
                    Delete
                  </button>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}

export default StudentList;

