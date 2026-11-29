db = db.getSiblingDB("lab8");
db.createCollection("students");
db.students.insertMany([
  { name: "Иван", group: "Вариант 5", task: "Docker" },
  { name: "Мария", group: "Вариант 5", task: "MongoDB" },
  { name: "Алексей", group: "Вариант 5", task: "Mongo Express" }
]);
