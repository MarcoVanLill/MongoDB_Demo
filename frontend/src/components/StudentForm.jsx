function StudentForm({
  formData,
  isEditing,
  isSubmitting,
  onChange,
  onReset,
  onSubmit,
}) {
  return (
    <section className="panel">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">Write</p>
          <h2>{isEditing ? "Update student" : "Create student"}</h2>
        </div>
      </div>

      <form className="student-form" onSubmit={onSubmit}>
        <label>
          Student Number
          <input
            name="studentNumber"
            onChange={onChange}
            placeholder="STU-2026-001"
            required
            value={formData.studentNumber}
          />
        </label>

        <div className="form-row">
          <label>
            First Name
            <input
              name="firstName"
              onChange={onChange}
              placeholder="Lebo"
              required
              value={formData.firstName}
            />
          </label>

          <label>
            Last Name
            <input
              name="lastName"
              onChange={onChange}
              placeholder="Mokoena"
              required
              value={formData.lastName}
            />
          </label>
        </div>

        <label>
          Email Address
          <input
            name="email"
            onChange={onChange}
            placeholder="lebo@example.com"
            required
            type="email"
            value={formData.email}
          />
        </label>

        <div className="form-row">
          <label>
            Course
            <input
              name="course"
              onChange={onChange}
              placeholder="Computer Science"
              required
              value={formData.course}
            />
          </label>

          <label>
            Year Level
            <input
              min="1"
              name="yearLevel"
              onChange={onChange}
              required
              type="number"
              value={formData.yearLevel}
            />
          </label>
        </div>

        <div className="form-actions">
          <button className="primary-button" disabled={isSubmitting} type="submit">
            {isSubmitting
              ? "Saving..."
              : isEditing
                ? "Update Student"
                : "Create Student"}
          </button>

          <button
            className="secondary-button"
            disabled={isSubmitting}
            onClick={onReset}
            type="button"
          >
            Clear
          </button>
        </div>
      </form>
    </section>
  );
}

export default StudentForm;

