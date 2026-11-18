
// ==========================================
// MARKAZ - FRONTEND JAVASCRIPT
// ==========================================


// ==========================================
// ГУЗАРИШИ САҲИФАҲО
// ==========================================

function showPage(pageId) {
    document.querySelectorAll(".page").forEach(page => {
        page.classList.remove("active");
    });

    const page = document.getElementById(pageId);

    if (!page) {
        console.error("Саҳифа ёфт нашуд:", pageId);
        return;
    }

    page.classList.add("active");

    const title = document.querySelector(
        `.sidebar button[onclick="showPage('${pageId}')"]`
    );

    if (title) {
        const pageTitle = document.getElementById("page-title");

        if (pageTitle) {
            pageTitle.textContent = title.textContent;
        }
    }

    if (pageId === "home") loadDashboard();
    if (pageId === "users") loadUsers();
    if (pageId === "groups") loadGroups();
    if (pageId === "students") loadStudents();
    if (pageId === "payments") loadPaymentData();
if (pageId === "debtors") loadDebtors();
if (pageId === "settings") loadCenterSettings();
}


// ==========================================
// ТАРҶУМА
// ==========================================

const translations = {
    tg: {
        subtitle: "Идоракунии марказ",
        home: "🏠 Саҳифаи асосӣ",
        groups: "👥 Гурӯҳҳо",
        debtors: "💰 Қарздорон",
        students: "🎓 Хонандагон",
        payments: "💳 Пардохтҳо",
        settings: "⚙️ Танзимот",
        users: "👤 Истифодабарандагон",
        welcome: "Хуш омадед!",
        income: "Даромад",
        addGroup: "+ Илова кардани гурӯҳ",
        noGroups: "Ҳоло гурӯҳ вуҷуд надорад.",
        name: "Ному насаб",
        group: "Гурӯҳ",
        debt: "Қарз"
    },

    ru: {
        subtitle: "Управление центром",
        home: "🏠 Главная",
        groups: "👥 Группы",
        debtors: "💰 Должники",
        students: "🎓 Ученики",
        payments: "💳 Платежи",
        settings: "⚙️ Настройки",
        users: "👤 Пользователи",
        welcome: "Добро пожаловать!",
        income: "Доход",
        addGroup: "+ Добавить группу",
        noGroups: "Групп пока нет.",
        name: "ФИО",
        group: "Группа",
        debt: "Долг"
    }
};


function changeLanguage() {
    const language = document.getElementById("language");

    if (!language) return;

    const lang = language.value;
    const dictionary = translations[lang];

    if (!dictionary) return;

    document.querySelectorAll("[data-t]").forEach(element => {
        const key = element.getAttribute("data-t");

        if (dictionary[key]) {
            element.textContent = dictionary[key];
        }
    });

    localStorage.setItem("language", lang);
}


// ==========================================
// ОҒОЗИ БАРНОМА
// ==========================================

function initApp() {
    console.log("MARKAZ JavaScript кор мекунад!");
     // Гирифтани гурӯҳҳо ҳангоми оғози барнома
    loadGroups();

    const language = document.getElementById("language");

    if (language) {
        language.value = localStorage.getItem("language") || "tg";
        changeLanguage();
    }

    // Тағйир додани забон
    if (language) {
        language.addEventListener("change", changeLanguage);
    }

    const loadDebtorsBtn = document.getElementById("loadDebtorsBtn");

if (loadDebtorsBtn) {
    loadDebtorsBtn.addEventListener("click", loadDebtors);
}


    // ======================================
    // СОХТАНИ ИСТИФОДАБАРАНДА
    // ======================================

    const userForm = document.getElementById("userForm");

    if (userForm) {
        userForm.addEventListener("submit", async function(e) {
            e.preventDefault();

            const message = document.getElementById("userMessage");

            const userData = {
                full_name: document.getElementById("fullName").value.trim(),
                username: document.getElementById("username").value.trim(),
                password: document.getElementById("password").value,
                role: "User",

                groups: document.getElementById("permGroups").checked,
                students: document.getElementById("permStudents").checked,
                teachers: document.getElementById("permTeachers").checked,
                payments: document.getElementById("permPayments").checked,
                debtors: document.getElementById("permDebtors").checked,
                settings: document.getElementById("permSettings").checked
            };

            if (message) {
                message.textContent = "Ирсоли маълумот...";
            }

            try {
                const response = await fetch("/users/create", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    credentials: "same-origin",
                    body: JSON.stringify(userData)
                });

                const result = await response.text();

                if (!response.ok) {
                    if (message) message.textContent = "Хато: " + result;
                    return;
                }

                if (message) {
                    message.textContent =
                        "Истифодабаранда бомуваффақият сохта шуд!";
                }

                userForm.reset();
                await loadUsers();

            } catch (error) {
                console.error("Хато:", error);

                if (message) {
                    message.textContent =
                        "Хатои пайвастшавӣ бо сервер!";
                }
            }
        });
    }


    // ======================================
    // ИЛОВАИ ГУРӮҲ
    // ======================================

    const groupForm = document.getElementById("createGroupForm");

    if (groupForm) {
        groupForm.addEventListener("submit", async function(e) {
            e.preventDefault();

            const message = document.getElementById("groupMessage");

            const groupData = {
                name: document.getElementById("groupName").value.trim(),
                course: document.getElementById("groupCourse").value,
                teacher: document.getElementById("groupTeacher").value.trim(),
                monthly_price: Number(
                    document.getElementById("groupPrice").value || 0
                )
            };

            if (!groupData.name) {
                if (message) message.textContent = "Номи гурӯҳро ворид кунед!";
                return;
            }

            if (message) {
                message.textContent = "Сабт шуда истодааст...";
            }

            try {
                const response = await fetch("/groups/create", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    credentials: "same-origin",
                    body: JSON.stringify(groupData)
                });

                const result = await response.text();

                if (!response.ok) {
                    if (message) message.textContent = "Хато: " + result;
                    return;
                }

                groupForm.reset();
                hideGroupForm();

                alert("Гурӯҳ бомуваффақият илова шуд!");

                await loadGroups();
                await loadDashboard();

            } catch (error) {
                console.error("Хатои гурӯҳ:", error);

                if (message) {
                    message.textContent =
                        "Хатои пайвастшавӣ бо сервер!";
                }
            }
        });
    }


    // ======================================
    // САБТИ ХОНАНДАИ НАВ + ИНТИХОБИ ГУРӮҲ
    // ======================================

    const studentForm = document.getElementById("createStudentForm");

    if (studentForm) {
        studentForm.addEventListener("submit", async function(e) {
            e.preventDefault();

            const message = document.getElementById("studentMessage");

            const fullName = document
                .getElementById("studentFullName")
                .value.trim();

            const phone = document
                .getElementById("studentPhone")
                .value.trim();
            const bookFee = Number(
                 document.getElementById("studentBookFee").value || 0
);    

           const groupSelect = document.getElementById("studentGroup");

console.log("Select:", groupSelect);
console.log("Value:", groupSelect?.value);
console.log("Options:", groupSelect?.options.length);

const groupID = Number(groupSelect?.value || 0);

if (!fullName) {
    if (message) message.textContent = "Ному насабро ворид кунед!";
    return;
}

if (!groupID) {
    if (message) {
        message.textContent = "Гурӯҳро интихоб кунед!";
    }
    return;
}

            if (message) {
                message.textContent = "Хонанда сабт шуда истодааст...";
            }

            try {
                // ҚАДАМИ 1: Сабти хонанда дар база

                const studentResponse = await fetch("/students/create", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                   body: JSON.stringify({
    full_name: fullName,
    phone: phone,
    book_fee: bookFee
})
                });

                if (!studentResponse.ok) {
                    const errorText = await studentResponse.text();
                    throw new Error(errorText);
                }

                const student = await studentResponse.json();

                const studentID = student.ID ?? student.id;

                if (!studentID) {
                    throw new Error(
                        "Хонанда сабт шуд, аммо ID-и ӯ аз сервер гирифта нашуд."
                    );
                }


                // ҚАДАМИ 2: Дохил кардани хонанда ба гурӯҳ

//const studentID = student.ID ?? student.id;

if (!studentID) {
    throw new Error("ID-и хонанда ёфт нашуд");
}

const enrollResponse = await fetch("/students/enroll", {
    method: "POST",
    headers: {
        "Content-Type": "application/json"
    },
    credentials: "same-origin",
    body: JSON.stringify({
        student_id: Number(studentID),
        group_id: groupID,
        book_fee: bookFee
    })
});
                // Ҳар ду амалиёт муваффақ шуданд

                studentForm.reset();

                if (message) {
                    message.textContent =
                        "Хонанда сабт ва ба гурӯҳ дохил карда шуд!";
                }

                alert(
                    "Хонанда бомуваффақият сабт ва ба гурӯҳ дохил карда шуд!"
                );

                await loadStudents();
                await loadDashboard();

            } catch (error) {
                console.error("Хатои сабти хонанда:", error);

                if (message) {
                    message.textContent = "Хато: " + error.message;
                }
            }
        });
    }


    // ======================================
    // БА ГУРӮҲИ ДИГАР ДОХИЛ КАРДАНИ ХОНАНДА
    // ======================================

    const enrollForm = document.getElementById("enrollStudentForm");

    if (enrollForm) {
        enrollForm.addEventListener("submit", async function(e) {
            e.preventDefault();

            const message = document.getElementById("enrollMessage");

            const studentSelect = document.getElementById("enrollStudent");
            const groupSelect = document.getElementById("enrollGroup");

            const data = {
                student_id: Number(studentSelect?.value),
                group_id: Number(groupSelect?.value)
            };

            if (!data.student_id || !data.group_id) {
                if (message) {
                    message.textContent =
                        "Хонанда ва гурӯҳро интихоб кунед!";
                }
                return;
            }

            if (message) {
                message.textContent = "Илова шуда истодааст...";
            }

            try {
                const response = await fetch("/students/enroll", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json"
                    },
                    credentials: "same-origin",
                    body: JSON.stringify(data)
                });

                const result = await response.text();

                if (!response.ok) {
                    if (message) message.textContent = "Хато: " + result;
                    return;
                }

                if (message) {
                    message.textContent =
                        "Хонанда ба гурӯҳ дохил карда шуд!";
                }

                await loadStudents();
                await loadDashboard();

            } catch (error) {
                console.error("Хатои дохилкунӣ:", error);

                if (message) {
                    message.textContent =
                        "Хатои пайвастшавӣ бо сервер!";
                }
            }
        });
    }

    // Dashboard ҳангоми оғози барнома
    loadDashboard();

    console.log("Барномаи MARKAZ омода аст!");
}


// ==========================================
// КУШОДАНИ ФОРМАИ ГУРӮҲ
// ==========================================

function showGroupForm() {
    const form = document.getElementById("groupForm");

    if (form) {
        form.style.display = "block";
    }
}


// ==========================================
// ПӮШИДАНИ ФОРМАИ ГУРӮҲ
// ==========================================

function hideGroupForm() {
    const form = document.getElementById("groupForm");

    if (form) {
        form.style.display = "none";
    }
}


// ==========================================
// DASHBOARD - ҲИСОБИ ХОНАНДАГОН ВА ГУРӮҲҲО
// ==========================================


async function loadDashboard() {
    try {
        const [
            studentsResponse,
            groupsResponse,
            debtorsResponse,
            incomeResponse
        ] = await Promise.all([
            fetch("/students/list", {
                credentials: "same-origin"
            }),
            fetch("/groups/list", {
                credentials: "same-origin"
            }),
            fetch("/payments/debtors", {
                credentials: "same-origin"
            }),
            fetch("/payments/summary", {
                credentials: "same-origin"
            })
        ]);

        if (
            !studentsResponse.ok ||
            !groupsResponse.ok ||
            !debtorsResponse.ok ||
            !incomeResponse.ok
        ) {
            console.warn("Dashboard: маълумот пурра гирифта нашуд.");
            return;
        }

        const students = await studentsResponse.json();
        const groups = await groupsResponse.json();
        const debtors = await debtorsResponse.json();
        const income = await incomeResponse.json();

        const studentCount = Array.isArray(students)
            ? students.length : 0;

        const groupCount = Array.isArray(groups)
            ? groups.length : 0;

        const debtorCount = Array.isArray(debtors)
            ? debtors.length : 0;

        document.getElementById("dashboardStudents").textContent =
            studentCount;

        document.getElementById("dashboardGroups").textContent =
            groupCount;

        document.getElementById("dashboardDebtors").textContent =
            debtorCount;

        document.getElementById("dashboardIncome").textContent =
            Number(income.income || 0).toLocaleString("ru-RU") + " сомонӣ";

    } catch (error) {
        console.error("Хатои Dashboard:", error);
    }
}


function showDashboardDetails(type) {
    const details = document.getElementById("dashboardDetails");
    const title = document.getElementById("dashboardDetailsTitle");
    const content = document.getElementById("dashboardDetailsContent");

    const pages = {
        students: {
            title: "🎓 Рӯйхати хонандагон",
            url: "/students/list",
            columns: [
                ["ID", ["id"]],
                ["Ному насаб", ["full_name", "fullname"]],
                ["Телефон", ["phone"]]
            ]
        },
        groups: {
            title: "👥 Рӯйхати гурӯҳҳо",
            url: "/groups/list",
            columns: [
                ["ID", ["id"]],
                ["Номи гурӯҳ", ["name", "group_name"]],
                ["Курс", ["course"]],
                ["Омӯзгор", ["teacher"]],
                ["Нархи моҳона", ["monthly_price"]]
            ]
        },
        debtors: {
            title: "💰 Рӯйхати қарздорон",
            url: "/payments/debtors",
            columns: [
                ["Хонанда", ["full_name"]],
                ["Гурӯҳ", ["group_name"]],
                ["Ҳамагӣ", ["total"]],
                ["Пардохт", ["paid"]],
                ["Қарз", ["remaining"]]
            ]
        },
        income: {
            title: "💳 Таърихи пардохтҳо",
            url: "/payments/list",
            columns: [
                ["Хонанда", ["full_name"]],
                ["Гурӯҳ", ["group_name"]],
                ["Маблағ", ["amount"]],
                ["Моҳ", ["month"]],
                ["Сол", ["year"]],
                ["Сана", ["paid_at"]]
            ]
        }
    };

    const page = pages[type];

    if (!page) return;

    title.textContent = page.title;
    content.textContent = "Маълумот бор шуда истодааст...";
    details.style.display = "block";

    fetch(page.url, {
        credentials: "same-origin"
    })
    .then(response => {
        if (!response.ok) {
            throw new Error("Хатои гирифтани маълумот: " + response.status);
        }
        return response.json();
    })
    .then(data => {
        content.textContent = "";

        if (!Array.isArray(data) || data.length === 0) {
            content.textContent = "Маълумот ёфт нашуд.";
            return;
        }

        const table = document.createElement("table");
        table.className = "dashboard-details-table";

        const thead = document.createElement("thead");
        const headerRow = document.createElement("tr");

        page.columns.forEach(column => {
            const th = document.createElement("th");
            th.textContent = column[0];
            headerRow.appendChild(th);
        });

        thead.appendChild(headerRow);
        table.appendChild(thead);

        const tbody = document.createElement("tbody");

        data.forEach(item => {
            const row = document.createElement("tr");

            page.columns.forEach(column => {
                const td = document.createElement("td");

                const key = column[1].find(
                    name => item[name] !== undefined && item[name] !== null
                );

                let value = key ? item[key] : "-";

                if (
                    ["amount", "total", "paid", "remaining",
                     "monthly_price"].includes(key)
                ) {
                    value = Number(value).toLocaleString("ru-RU") + " сомонӣ";
                }

                if (key === "paid_at") {
                    value = new Date(value).toLocaleString("ru-RU");
                }

                td.textContent = value;
                row.appendChild(td);
            });

            tbody.appendChild(row);
        });

        table.appendChild(tbody);
        content.appendChild(table);
    })
    .catch(error => {
        console.error("Dashboard details:", error);
        content.textContent = "Хатогӣ ҳангоми гирифтани маълумот.";
    });

    details.scrollIntoView({
        behavior: "smooth",
        block: "start"
    });
}

function closeDashboardDetails() {
    document.getElementById("dashboardDetails").style.display = "none";
}

// ==========================================
// ГИРИФТАНИ РӮЙХАТИ ГУРӮҲҲО
// ==========================================


async function loadGroups() {
    const container = document.getElementById("group-list");

    try {
        const response = await fetch("/groups/list", {
            credentials: "same-origin"
        });

        if (!response.ok) {
            const error = await response.text();
            container.textContent = "Хато: " + error;
            return;
        }

        const groups = await response.json();

        fillGroupSelect(groups);

        if (!container) return;

        container.innerHTML = "";

        if (!groups || groups.length === 0) {
            container.textContent = "Ҳоло гурӯҳ вуҷуд надорад.";
            await loadDashboard();
            return;
        }

        const table = document.createElement("table");
        const thead = document.createElement("thead");
        const headerRow = document.createElement("tr");

        ["Номи гурӯҳ", "Курс", "Омӯзгор", "Нархи моҳона"]
            .forEach(header => {
                const th = document.createElement("th");
                th.textContent = header;
                headerRow.appendChild(th);
            });

        thead.appendChild(headerRow);
        table.appendChild(thead);

        const tbody = document.createElement("tbody");

        groups.forEach(group => {
            const tr = document.createElement("tr");

            const name = group.name ?? group.Name;
            const course = group.course ?? group.Course;
            const teacher = group.teacher ?? group.Teacher;
            const price = group.monthly_price ?? group.MonthlyPrice ?? 0;
            const groupID = group.ID ?? group.id;

            const nameCell = document.createElement("td");
            const link = document.createElement("button");

            link.type = "button";
            link.textContent = name;
            link.style.cursor = "pointer";

            link.onclick = () => openGroupStudents(groupID, name);

            nameCell.appendChild(link);
            tr.appendChild(nameCell);

            [course, teacher, price + " сомонӣ"].forEach(value => {
                const td = document.createElement("td");
                td.textContent = value ?? "";
                tr.appendChild(td);
            });

            tbody.appendChild(tr);
        });

        table.appendChild(tbody);
        container.appendChild(table);

        await loadDashboard();

    } catch (error) {
        console.error("Хатои гирифтани гурӯҳҳо:", error);
        container.textContent = "Хатои пайвастшавӣ бо сервер!";
    }
}


// КУШОДАНИ ХОНАНДАГОНИ ГУРӮҲ
async function openGroupStudents(groupID, groupName) {
    const groupList = document.getElementById("group-list");
    const studentsBox = document.getElementById("groupStudents");
    const title = document.getElementById("selectedGroupTitle");
    const tbody = document.getElementById("groupStudentsTable");

    groupList.style.display = "none";
    studentsBox.style.display = "block";

    title.textContent = "Хонандагони гурӯҳ: " + groupName;
    tbody.innerHTML = "<tr><td colspan='3'>Бор карда мешавад...</td></tr>";

    try {
        const response = await fetch(
            "/groups/students?id=" + encodeURIComponent(groupID),
            { credentials: "same-origin" }
        );

        if (!response.ok) {
            const error = await response.text();
            tbody.innerHTML = "";
            const row = tbody.insertRow();
            row.insertCell().colSpan = 3;
            row.cells[0].textContent = "Хато: " + error;
            return;
        }

        const students = await response.json();
        tbody.innerHTML = "";

        if (!students || students.length === 0) {
            const row = tbody.insertRow();
            row.insertCell().colSpan = 3;
            row.cells[0].textContent = "Дар ин гурӯҳ ҳоло хонанда нест.";
            return;
        }

        students.forEach(student => {
    const row = tbody.insertRow();

    const id = student.ID ?? student.id;
    const name = student.full_name ?? student.FullName;
    const phone = student.phone ?? student.Phone;

    row.insertCell().textContent = id;
    row.insertCell().textContent = name ?? "";
    row.insertCell().textContent = phone ?? "";

    const actionCell = row.insertCell();
    const button = document.createElement("button");

    button.textContent = "Аз гурӯҳ хориҷ кардан";
    button.type = "button";

    button.onclick = async () => {
        if (!confirm("Оё хонандаро аз ин гурӯҳ хориҷ мекунед?")) {
            return;
        }

        const result = await fetch("/students/remove-from-group", {
            method: "POST",
            credentials: "same-origin",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({
                student_id: id,
                group_id: Number(groupID)
            })
        });

        if (!result.ok) {
            alert("Хатогӣ ҳангоми хориҷ кардани хонанда!");
            return;
        }

        alert("Хонанда аз гурӯҳ хориҷ карда шуд.");
        openGroupStudents(groupID, groupName);
    };

    actionCell.appendChild(button);
});

    } catch (error) {
        console.error(error);
        tbody.innerHTML = "<tr><td colspan='3'>Хатои пайвастшавӣ!</td></tr>";
    }
}


// БОЗГАШТ БА РӮЙХАТИ ГУРӮҲҲО
function closeGroupStudents() {
    document.getElementById("groupStudents").style.display = "none";
    document.getElementById("group-list").style.display = "block";
}



// ==========================================
// РӮЙХАТИ ХОНАНДАГОН
// ==========================================

async function loadStudents() {
    const tbody = document.getElementById("studentsTable");

    try {
        const [studentsResponse, groupsResponse] = await Promise.all([
            fetch("/students/list", {
                credentials: "same-origin"
            }),

            fetch("/groups/list", {
                credentials: "same-origin"
            })
        ]);

        if (!studentsResponse.ok) {
            throw new Error(
                "Хатои гирифтани хонандагон: " +
                await studentsResponse.text()
            );
        }

        if (!groupsResponse.ok) {
            throw new Error(
                "Хатои гирифтани гурӯҳҳо: " +
                await groupsResponse.text()
            );
        }

        const students = await studentsResponse.json();
        const groups = await groupsResponse.json();

        fillStudentSelect(students);
        fillGroupSelect(groups);

        if (!tbody) {
            await loadDashboard();
            return;
        }

        tbody.innerHTML = "";

        if (!students || students.length === 0) {
            const tr = document.createElement("tr");
            const td = document.createElement("td");

            td.colSpan = 5;
            td.textContent = "Ҳоло хонанда вуҷуд надорад.";

            tr.appendChild(td);
            tbody.appendChild(tr);

            await loadDashboard();
            return;
        }

        students.forEach(student => {
            const tr = document.createElement("tr");

            const studentId = student.ID ?? student.id;
            const fullName = student.full_name ?? student.FullName ?? "";
            const phone = student.phone ?? student.Phone ?? "";
            const studentGroups = student.groups ?? student.Groups ?? [];

            // ID
            const idCell = document.createElement("td");
            idCell.textContent = studentId;
            tr.appendChild(idCell);

            // Ному насаб
            const nameCell = document.createElement("td");

const nameButton = document.createElement("button");
console.log("Тугмаи хонанда сохта шуд:", fullName);
nameButton.type = "button";
nameButton.textContent = fullName;
nameButton.style.background = "transparent";
nameButton.style.border = "none";
nameButton.style.color = "#2563eb";
nameButton.style.cursor = "pointer";
nameButton.style.fontWeight = "bold";

nameButton.onclick = function () {
    openStudentDetails(studentId);
};

nameCell.appendChild(nameButton);
tr.appendChild(nameCell);
            // Телефон
            const phoneCell = document.createElement("td");
            phoneCell.textContent = phone;
            tr.appendChild(phoneCell);

            // Гурӯҳҳо
            const groupsCell = document.createElement("td");

            if (!studentGroups || studentGroups.length === 0) {
                groupsCell.textContent = "Ба гурӯҳ дохил нашудааст";
            } else {
                studentGroups.forEach(group => {
                    const groupId = group.ID ?? group.id;
                    const groupName = group.name ?? group.Name ?? "";

                    const groupBox = document.createElement("div");
                    groupBox.style.marginBottom = "6px";

                    const groupText = document.createElement("span");
                    groupText.textContent = groupName + " ";

                    const removeButton = document.createElement("button");

                    removeButton.type = "button";
                    removeButton.textContent = "Хориҷ кардан";
                    removeButton.style.background = "#dc2626";
                    removeButton.style.color = "white";

                    removeButton.onclick = function() {
                        removeStudentFromGroup(studentId, groupId);
                    };

                    groupBox.appendChild(groupText);
                    groupBox.appendChild(removeButton);

                    groupsCell.appendChild(groupBox);
                });
            }

            tr.appendChild(groupsCell);

            // Амалҳо
            const actionCell = document.createElement("td");
            actionCell.textContent = "—";
            tr.appendChild(actionCell);

            tbody.appendChild(tr);
        });

        await loadDashboard();

    } catch (error) {
        console.error("Хатои хонандагон:", error);

        if (tbody) {
            tbody.innerHTML = "";

            const tr = document.createElement("tr");
            const td = document.createElement("td");

            td.colSpan = 5;
            td.textContent = error.message;

            tr.appendChild(td);
            tbody.appendChild(tr);
        }
    }
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, char => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#039;"
    })[char]);
}


async function openStudentDetails(studentId) {
    const modal = document.getElementById("studentDetailsModal");
    const content = document.getElementById("studentDetailsContent");

    modal.style.display = "flex";
    content.innerHTML = "Маълумот бор шуда истодааст...";

    try {
        const response = await fetch(
            `/students/details?student_id=${studentId}`,
            { credentials: "same-origin" }
        );

        if (!response.ok) {
            throw new Error(await response.text());
        }

        const data = await response.json();

        const student = data.student;

        const groupsHTML = (data.groups || []).map(group => `
            <tr>
                <td>${escapeHTML(group.group_name)}</td>
                <td>${group.monthly_total} сомонӣ</td>
                <td>${group.paid_this_month} сомонӣ</td>
                <td>${group.remaining_this_month} сомонӣ</td>
            </tr>
        `).join("");

        const paymentsHTML = (data.payments || []).map(payment => `
            <tr>
                <td>${escapeHTML(new Date(payment.paid_at).toLocaleDateString("tg-TJ"))}</td>
                <td>${payment.amount} сомонӣ</td>
                <td>${payment.month}/${payment.year}</td>
            </tr>
        `).join("");

        content.innerHTML = `
            <h3>Маълумоти шахсӣ</h3>
            <p><b>Ном:</b> ${escapeHTML(student.full_name)}</p>
            <p><b>Телефон:</b> ${escapeHTML(student.phone)}</p>

            <hr>

            <h3>Гурӯҳҳо ва қарзҳо</h3>
            <table>
                <thead>
                    <tr>
                        <th>Гурӯҳ</th>
                        <th>Ҳамагӣ</th>
                        <th>Пардохт</th>
                        <th>Қарз</th>
                    </tr>
                </thead>
                <tbody>
                    ${groupsHTML || "<tr><td colspan='4'>Гурӯҳ нест</td></tr>"}
                </tbody>
            </table>

            <hr>

            <h3>Ҳисоби умумӣ</h3>
            <p><b>Бақияи маблағ:</b> ${data.balance} сомонӣ</p>
            <p><b>Пардохтҳои сабтшуда:</b> ${data.total_paid} сомонӣ</p>

            <hr>

            <h3>Таърихи пардохтҳо</h3>
            <table>
                <thead>
                    <tr>
                        <th>Сана</th>
                        <th>Маблағ</th>
                        <th>Моҳ</th>
                    </tr>
                </thead>
                <tbody>
                    ${paymentsHTML || "<tr><td colspan='3'>Пардохт нест</td></tr>"}
                </tbody>
            </table>
        `;

    } catch (error) {
        console.error(error);
        content.textContent = "Хато: " + error.message;
    }
}

function closeStudentDetails() {
    document.getElementById("studentDetailsModal").style.display = "none";
}


// ==========================================
// ИНТИХОБИ ХОНАНДА
// ==========================================

function fillStudentSelect(students) {
    const selects = [
        document.getElementById("enrollStudent"),
        document.getElementById("paymentStudent")
    ];

    selects.forEach(select => {
        if (!select) return;

        const oldValue = select.value;

        select.innerHTML =
            '<option value="">Хонандаро интихоб кунед</option>';

        students.forEach(student => {
            const option = document.createElement("option");

            option.value = student.ID ?? student.id;
            option.textContent =
                student.full_name ?? student.FullName ?? "";

            select.appendChild(option);
        });

        if (oldValue) select.value = oldValue;
    });
}
// ==========================================
// ИНТИХОБИ ГУРӮҲ
// ҲАМ БАРОИ ХОНАНДАИ НАВ ВА ҲАМ МАВҶУДА
// ==========================================


function fillGroupSelect(groups) {
    const selects = [
        document.getElementById("enrollGroup"),
        document.getElementById("studentGroup"),
        document.getElementById("paymentGroup")
    ];

    if (!Array.isArray(groups)) {
        console.error("Рӯйхати гурӯҳҳо нодуруст аст:", groups);
        return;
    }

    selects.forEach(select => {
        if (!select) return;

        const oldValue = select.value;

        select.innerHTML =
            '<option value="">Гурӯҳро интихоб кунед</option>';

        groups.forEach(group => {
            const id = group.ID ?? group.id;
            const name = group.name ?? group.Name;

            if (!id || !name) return;

            const option = document.createElement("option");
            option.value = id;
            option.textContent = name;

            select.appendChild(option);
        });

        if (oldValue) select.value = oldValue;
    });
}


// ==========================================
// ХОРИҶ КАРДАНИ ХОНАНДА АЗ ЯК ГУРӮҲ
// ==========================================

async function removeStudentFromGroup(studentId, groupId) {
    if (!confirm("Оё хонандаро аз ҳамин гурӯҳ хориҷ мекунед?")) {
        return;
    }

    try {
        const response = await fetch("/students/remove-from-group", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            credentials: "same-origin",
            body: JSON.stringify({
                student_id: Number(studentId),
                group_id: Number(groupId)
            })
        });

        const result = await response.text();

        if (!response.ok) {
            alert("Хато: " + result);
            return;
        }

        alert("Хонанда аз ин гурӯҳ хориҷ карда шуд!");

        await loadStudents();
        await loadDashboard();

    } catch (error) {
        console.error("Хатои хориҷкунӣ:", error);
        alert("Хатои пайвастшавӣ бо сервер!");
    }
}


// ==========================================
// РӮЙХАТИ ИСТИФОДАБАРАНДАГОН
// ==========================================

async function loadUsers() {
    const tbody = document.getElementById("usersTable");

    if (!tbody) return;

    tbody.innerHTML =
        `<tr><td colspan="5">Боргирӣ...</td></tr>`;

    try {
        const response = await fetch("/users/list", {
            credentials: "same-origin"
        });

        if (!response.ok) {
            tbody.innerHTML =
                `<tr><td colspan="5">Хато дар гирифтани маълумот</td></tr>`;
            return;
        }

        const users = await response.json();

        const meResponse = await fetch("/auth/me", {
            credentials: "same-origin"
        });

        let isDirector = false;

        if (meResponse.ok) {
            const me = await meResponse.json();

            isDirector =
                me.role === "Director" ||
                me.Role === "Director";
        }

        tbody.innerHTML = "";

        if (!users || users.length === 0) {
            tbody.innerHTML =
                `<tr><td colspan="5">Истифодабаранда нест.</td></tr>`;
            return;
        }

        users.forEach(user => {
            const id = user.ID ?? user.id;
            const role = user.role ?? user.Role;

            const tr = document.createElement("tr");

            const values = [
                id,
                user.full_name ?? user.FullName,
                user.username ?? user.Username,
                role
            ];

            values.forEach(value => {
                const td = document.createElement("td");
                td.textContent = value ?? "";
                tr.appendChild(td);
            });

            const actionTd = document.createElement("td");

            const editButton = document.createElement("button");
            editButton.textContent = "Таҳрир";
            editButton.onclick = () => editUser(user);

            actionTd.appendChild(editButton);

            if (isDirector && role !== "Director") {
                const deleteButton = document.createElement("button");

                deleteButton.textContent = "Нест кардан";
                deleteButton.style.background = "#dc2626";
                deleteButton.style.color = "white";
                deleteButton.style.marginLeft = "8px";

                deleteButton.onclick = () => deleteUser(id);

                actionTd.appendChild(deleteButton);
            }

            tr.appendChild(actionTd);
            tbody.appendChild(tr);
        });

    } catch (error) {
        console.error(error);

        tbody.innerHTML =
            `<tr><td colspan="5">Хатои пайвастшавӣ!</td></tr>`;
    }
}


// ==========================================
// НЕСТ КАРДАНИ ИСТИФОДАБАРАНДА
// ==========================================

async function deleteUser(id) {
    if (!confirm("Оё мехоҳед ин истифодабарандаро нест кунед?")) {
        return;
    }

    try {
        const response = await fetch(`/users/delete?id=${id}`, {
            method: "DELETE",
            credentials: "same-origin"
        });

        if (!response.ok) {
            const message = await response.text();
            alert(message);
            return;
        }

        alert("Истифодабаранда нест карда шуд!");

        await loadUsers();

    } catch (error) {
        console.error(error);
        alert("Хатои пайвастшавӣ!");
    }
}


// ==========================================
// КУШОДАНИ РАВЗАНАИ ТАҲРИРИ ИСТИФОДАБАРАНДА
// ==========================================

async function editUser(user) {
    const userId = user.ID ?? user.id;

    try {
        const response = await fetch(
            "/users/permissions?id=" + userId,
            {
                credentials: "same-origin"
            }
        );

        if (!response.ok) {
            alert("Хатои гирифтани иҷозатҳо");
            return;
        }

        const p = await response.json();

        document.getElementById("editUserId").value = userId;

        document.getElementById("editFullName").value =
            user.full_name ?? user.FullName ?? "";

        document.getElementById("editGroups").checked = p.CanViewGroups;
        document.getElementById("editStudents").checked = p.CanViewStudents;
        document.getElementById("editTeachers").checked = p.CanViewTeachers;
        document.getElementById("editPayments").checked = p.CanViewPayments;
        document.getElementById("editDebtors").checked = p.CanViewDebtors;
        document.getElementById("editSettings").checked = p.CanViewSettings;

        document.getElementById("editUserMessage").textContent = "";

        document.getElementById("editUserModal").style.display = "flex";

    } catch (error) {
        console.error(error);
        alert("Хатои пайвастшавӣ бо сервер!");
    }
}


// ==========================================
// ПӮШИДАНИ РАВЗАНА
// ==========================================

function closeEditModal() {
    const modal = document.getElementById("editUserModal");

    if (modal) {
        modal.style.display = "none";
    }
}


// ==========================================
// САБТИ ТАҒЙИРОТИ ИСТИФОДАБАРАНДА
// ==========================================

async function saveUserChanges() {
    const userId = document.getElementById("editUserId").value;
    const message = document.getElementById("editUserMessage");

    const updatedData = {
        full_name: document.getElementById("editFullName").value.trim(),
        groups: document.getElementById("editGroups").checked,
        students: document.getElementById("editStudents").checked,
        teachers: document.getElementById("editTeachers").checked,
        payments: document.getElementById("editPayments").checked,
        debtors: document.getElementById("editDebtors").checked,
        settings: document.getElementById("editSettings").checked
    };

    if (!updatedData.full_name) {
        message.textContent = "Ному насабро нависед!";
        return;
    }

    message.textContent = "Сабт шуда истодааст...";

    try {
        const response = await fetch(
            "/users/update?id=" + userId,
            {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json"
                },
                credentials: "same-origin",
                body: JSON.stringify(updatedData)
            }
        );

        if (!response.ok) {
            const error = await response.text();
            message.textContent = "Хато: " + error;
            return;
        }

        message.textContent =
            "Тағйирот бомуваффақият сабт шуд!";

        await loadUsers();

        setTimeout(() => {
            closeEditModal();
        }, 1000);

    } catch (error) {
        console.error(error);

        message.textContent =
            "Хатои пайвастшавӣ бо сервер!";
    }
}
// ==========================================
// МАЪЛУМОТИ САҲИФАИ ПАРДОХТҲО
// ==========================================

async function loadPaymentData() {
    try {
        const [studentsResponse, groupsResponse] = await Promise.all([
            fetch("/students/list"),
            fetch("/groups/list")
        ]);

        if (!studentsResponse.ok || !groupsResponse.ok) {
            throw new Error("Маълумот гирифта нашуд");
        }

        const students = await studentsResponse.json();
        const groups = await groupsResponse.json();

        fillStudentSelect(students);
        fillGroupSelect(groups);

        const now = new Date();

        const month = document.getElementById("paymentMonth");
        const year = document.getElementById("paymentYear");

        if (month && !month.value) {
            month.value = now.getMonth() + 1;
        }

        if (year && !year.value) {
            year.value = now.getFullYear();
        }

    } catch (error) {
        console.error("Хатои маълумоти пардохт:", error);
    }
}


// ==========================================
// САБТИ ПАРДОХТ
// ==========================================

const paymentForm = document.getElementById("createPaymentForm");

if (paymentForm) {
    paymentForm.addEventListener("submit", async function(e) {
        e.preventDefault();

        const message = document.getElementById("paymentMessage");

        const data = {
            student_id: Number(document.getElementById("paymentStudent").value),
            group_id: Number(document.getElementById("paymentGroup").value),
            month: Number(document.getElementById("paymentMonth").value),
            year: Number(document.getElementById("paymentYear").value),
            amount: Number(document.getElementById("paymentAmount").value)
        };

        if (!data.student_id || !data.group_id || !data.amount) {
            message.textContent = "Ҳамаи маълумотро дуруст пур кунед!";
            return;
        }

        message.textContent = "Пардохт сабт шуда истодааст...";

        try {
            const response = await fetch("/payments/create", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                credentials: "same-origin",
                body: JSON.stringify(data)
            });

            if (!response.ok) {
                const error = await response.text();
                message.textContent = "Хато: " + error;
                return;
            }

            const result = await response.json();

            message.textContent =
                result.message || "Пардохт бомуваффақият сабт шуд!";

            document.getElementById("paymentTotal").textContent =
                (result.total ?? 0) + " сомонӣ";

            document.getElementById("paymentPaid").textContent =
                (result.paid ?? 0) + " сомонӣ";

            document.getElementById("paymentRemaining").textContent =
                (result.remaining ?? 0) + " сомонӣ";

            document.getElementById("paymentAmount").value = "";

            await loadDebtors();

        } catch (error) {
            console.error("Хатои пардохт:", error);
            message.textContent = "Хатои пайвастшавӣ бо сервер!";
        }
    });
}


// ==========================================
// РӮЙХАТИ ҚАРЗДОРОН
// ==========================================

async function loadDebtors() {
    const tbody = document.getElementById("debtorsTable");
    const message = document.getElementById("debtorsMessage");

    if (!tbody) return;

    const month = document.getElementById("debtorMonth");
    const year = document.getElementById("debtorYear");

    const now = new Date();

    if (month && !month.value) {
        month.value = now.getMonth() + 1;
    }

    if (year && !year.value) {
        year.value = now.getFullYear();
    }

    const selectedMonth = month.value;
    const selectedYear = year.value;

    tbody.innerHTML =
        '<tr><td colspan="7">Бор карда мешавад...</td></tr>';

    try {
        const response = await fetch(
            `/payments/debtors?month=${selectedMonth}&year=${selectedYear}`,
            { credentials: "same-origin" }
        );

        if (!response.ok) {
            throw new Error(await response.text());
        }

        const debtors = await response.json();

        tbody.innerHTML = "";

        if (!Array.isArray(debtors) || debtors.length === 0) {
            tbody.innerHTML =
                '<tr><td colspan="7">Қарздор нест.</td></tr>';

            if (message) message.textContent = "";
            return;
        }

        debtors.forEach(debtor => {
            const row = document.createElement("tr");

            const values = [
                debtor.student_id,
                debtor.full_name,
                debtor.phone,
                debtor.group_name,
                debtor.total,
                debtor.paid,
                debtor.remaining
            ];

            values.forEach(value => {
                const cell = document.createElement("td");
                cell.textContent = value ?? "";
                row.appendChild(cell);
            });

            tbody.appendChild(row);
        });

        if (message) {
            message.textContent =
                "Шумораи қарздорон: " + debtors.length;
        }

    } catch (error) {
        console.error("Хатои қарздорон:", error);

        tbody.innerHTML =
            '<tr><td colspan="7">Хато: ' +
            error.message +
            '</td></tr>';
    }
}

// ==========================================
// ОҒОЗИ БАРНОМА
// ==========================================

if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initApp);
} else {
    initApp();
}

// Бор кардани маълумоти марказ


async function loadCenterSettings() {
    try {
        const response = await fetch("/settings/center");

        if (!response.ok) {
            throw new Error("Хатои гирифтани маълумот");
        }

        const data = await response.json();

        document.getElementById("centerName").value = data.name || "";
        document.getElementById("centerAddress").value = data.address || "";
        document.getElementById("centerPhone").value = data.phone || "";

    } catch (error) {
        console.error("Center settings:", error);
    }
}

function initCenterSettings() {
    const form = document.getElementById("centerSettingsForm");

    if (!form) {
        console.error("Center form ёфт нашуд!");
        return;
    }

    console.log("Center form пайваст шуд!");

    form.addEventListener("submit", async function(e) {
        e.preventDefault();

        const data = {
            name: document.getElementById("centerName").value.trim(),
            address: document.getElementById("centerAddress").value.trim(),
            phone: document.getElementById("centerPhone").value.trim()
        };

        const message = document.getElementById("centerSettingsMessage");

        try {
            const response = await fetch("/settings/center/save", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify(data)
            });

            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.message || "Хатои сабт");
            }

            message.textContent = "Маълумоти марказ бомуваффақият сабт шуд!";
            message.style.color = "green";

            await loadCenterSettings();

        } catch (error) {
            message.textContent = error.message;
            message.style.color = "red";
        }
    });
}

if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initCenterSettings);
} else {
    initCenterSettings();
}


