import { useEffect, useState } from "react";
import {
  createStudent,
  deleteStudent,
  getStudent,
  listStudents,
  updateStudent,
} from "./api/students";
import StudentDetail from "./components/StudentDetail";
import StudentForm from "./components/StudentForm";
import StudentList from "./components/StudentList";

const emptyForm = {
  studentNumber: "",
  firstName: "",
  lastName: "",
  email: "",
  course: "",
  yearLevel: "1",
};

function App() {
  const [students, setStudents] = useState([]);
  const [selectedStudent, setSelectedStudent] = useState(null);
  const [selectedStudentId, setSelectedStudentId] = useState("");
  const [formData, setFormData] = useState(emptyForm);
  const [editingId, setEditingId] = useState("");
  const [isLoadingList, setIsLoadingList] = useState(true);
  const [isLoadingDetail, setIsLoadingDetail] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  useEffect(() => {
    void loadStudents();
  }, []);

  const loadStudents = async () => {
    setIsLoadingList(true);
    setErrorMessage("");

    try {
      const response = await listStudents();
      setStudents(response ?? []);
    } catch (error) {
      setErrorMessage(error.message);
    } finally {
      setIsLoadingList(false);
    }
  };

  const handleInputChange = (event) => {
    const { name, value } = event.target;
    setFormData((current) => ({
      ...current,
      [name]: value,
    }));
  };

  const resetForm = () => {
    setFormData(emptyForm);
    setEditingId("");
  };

  const selectStudent = async (id) => {
    setSelectedStudentId(id);
    setIsLoadingDetail(true);
    setErrorMessage("");

    try {
      const response = await getStudent(id);
      setSelectedStudent(response);
    } catch (error) {
      setErrorMessage(error.message);
    } finally {
      setIsLoadingDetail(false);
    }
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    setIsSubmitting(true);
    setErrorMessage("");
    setSuccessMessage("");

    const payload = {
      ...formData,
      yearLevel: Number(formData.yearLevel),
    };

    try {
      if (editingId) {
        const updatedStudent = await updateStudent(editingId, payload);
        setSuccessMessage("Student updated successfully.");
        setSelectedStudent(updatedStudent);
        setSelectedStudentId(updatedStudent.id);
      } else {
        const createdStudent = await createStudent(payload);
        setSuccessMessage("Student created successfully.");
        setSelectedStudent(createdStudent);
        setSelectedStudentId(createdStudent.id);
      }

      await loadStudents();
      resetForm();
    } catch (error) {
      setErrorMessage(error.message);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleEdit = (student) => {
    setEditingId(student.id);
    setFormData({
      studentNumber: student.studentNumber,
      firstName: student.firstName,
      lastName: student.lastName,
      email: student.email,
      course: student.course,
      yearLevel: String(student.yearLevel),
    });
    setSuccessMessage("");
    setErrorMessage("");
  };

  const handleDelete = async (id) => {
    const confirmed = window.confirm("Delete this student record?");
    if (!confirmed) {
      return;
    }

    setErrorMessage("");
    setSuccessMessage("");

    try {
      await deleteStudent(id);
      setSuccessMessage("Student deleted successfully.");

      if (selectedStudentId === id) {
        setSelectedStudent(null);
        setSelectedStudentId("");
      }

      if (editingId === id) {
        resetForm();
      }

      await loadStudents();
    } catch (error) {
      setErrorMessage(error.message);
    }
  };

  return (
    <main className="page-shell">
      <section className="hero">
        <p className="eyebrow">MongoDB CRUD Demo</p>
        <h1>Student management, ready for your demo flow.</h1>
        <p className="hero-copy">
          Use the form to create or update students, then use the list and detail
          panel to demonstrate the rest of the CRUD journey.
        </p>
        <div className="hero-metrics">
          <article className="metric-card">
            <span>Total students</span>
            <strong>{students.length}</strong>
          </article>
          <article className="metric-card">
            <span>Active collection</span>
            <strong>students</strong>
          </article>
          <article className="metric-card">
            <span>API base</span>
            <strong>Go + MongoDB</strong>
          </article>
        </div>
      </section>

      {(errorMessage || successMessage) && (
        <section className="status-row">
          {errorMessage && <p className="status-message error">{errorMessage}</p>}
          {successMessage && (
            <p className="status-message success">{successMessage}</p>
          )}
        </section>
      )}

      <section className="content-grid">
        <div className="stack">
          <StudentForm
            formData={formData}
            isEditing={Boolean(editingId)}
            isSubmitting={isSubmitting}
            onChange={handleInputChange}
            onReset={resetForm}
            onSubmit={handleSubmit}
          />

          <StudentDetail
            isLoading={isLoadingDetail}
            student={selectedStudent}
          />
        </div>

        <StudentList
          isLoading={isLoadingList}
          onDelete={handleDelete}
          onEdit={handleEdit}
          onRefresh={loadStudents}
          onSelect={selectStudent}
          selectedStudentId={selectedStudentId}
          students={students}
        />
      </section>
    </main>
  );
}

export default App;

