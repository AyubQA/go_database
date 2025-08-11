package database

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DBType - тип базы данных (SUAI или UNECON)
type DBType int

// Константы для типов баз данных
const (
	SUAI   DBType = iota // 0
	UNECON               // 1
)

// Database - структура, представляющая базу данных.
// Содержит пути к файлам и таблицы пользователей
type Database struct {
	PathToSuaiDB   string        // Путь к файлу с данными SUAI
	PathToUneconDB string        // Путь к файлу с данными UNECON
	SuaiUsers      *Table[*User] // Таблица пользователей SUAI
	UneconUsers    *Table[*User] // Таблица пользователей UNECON
}

// NewDatabase создает новую базу данных или загружает существующую.
// Принимает пути к файлам SUAI и UNECON.
// Возвращает инициализированную *Database.
func NewDatabase(pathToSuaiDB, pathToUneconDB string) *Database {
	db := &Database{
		PathToSuaiDB:   pathToSuaiDB,
		PathToUneconDB: pathToUneconDB,
	}

	// Проверяем, существует ли файл SUAI. Если нет — создаем.
	if _, err := os.Stat(pathToSuaiDB); os.IsNotExist(err) {
		dir := filepath.Dir(pathToSuaiDB)              // Получаем директорию файла
		if err := os.MkdirAll(dir, 0755); err != nil { // Создаем директорию (если её нет)
			fmt.Println("Error creating directory:", err)
		}

		file, err := os.Create(pathToSuaiDB) // Создаем файл
		if err != nil {
			fmt.Println("Error creating file:", err)
		}

		file.Close()
		db.SuaiUsers = NewTable[*User]("suai") // Инициализируем пустую таблицу
	} else {
		// Если файл существует, загружаем данные из него
		db.SuaiUsers = db.openTable(pathToSuaiDB, "suai")
	}

	// Аналогично для UNECON
	if _, err := os.Stat(pathToUneconDB); os.IsNotExist(err) {
		dir := filepath.Dir(pathToUneconDB)
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Println("Error creating directory:", err)
		}

		file, err := os.Create(pathToUneconDB)
		if err != nil {
			fmt.Println("Error creating file:", err)
		}

		file.Close()
		db.UneconUsers = NewTable[*User]("unecon")
	} else {
		db.UneconUsers = db.openTable(pathToUneconDB, "unecon")
	}

	return db
}

/* openTable загружает данные из файла в таблицу
 Принимает:
 - filePath: путь к файлу с данными
 - tableName: название таблицы ("suai" или "unecon")
Возвращает:
 - *Table[*User]: таблицу с загруженными пользователями  */

func (db *Database) openTable(filePath, tableName string) *Table[*User] {
	table := NewTable[*User](tableName) // Создаем новую таблицу

	file, err := os.Open(filePath) // Открываем файл
	if err != nil {
		fmt.Println("Error opening file:", err)
		return table // Возвращаем пустую таблицу в случае ошибки
	}
	defer file.Close() // Закрываем файл после завершения

	scanner := bufio.NewScanner(file) // Сканируем файл построчно
	for scanner.Scan() {
		line := scanner.Text()           // Читаем строку
		data := strings.Split(line, ",") // Разбиваем строку по запятым

		// Проверяем, что в строке достаточно данных (минимум 7 полей)
		if len(data) >= 7 {
			id, _ := strconv.Atoi(data[0])          // Парсим ID (первое поле)
			yearOfBirth, _ := strconv.Atoi(data[2]) // Парсим год рождения (третье поле)

			// Создаем нового пользователя
			user := NewUser(
				id,
				data[1], // Имя
				yearOfBirth,
				data[3], // Фамилия
				data[4], // Отчество
				data[5], // Email
				data[6], // Телефон
			)

			table.Insert(user) // Добавляем пользователя в таблицу
		}
	}

	return table
}

// Save сохраняет все данные указанной таблицы (SUAI или UNECON) в файл
// Перезаписывает весь файл заново
// Принимает:
//   - dbType: тип базы данных (SUAI или UNECON)
func (db *Database) Save(dbType DBType) {
	var filePath string
	var users *Table[*User]

	// Выбираем нужный путь и таблицу в зависимости от типа БД
	switch dbType {
	case SUAI:
		filePath = db.PathToSuaiDB
		users = db.SuaiUsers
	case UNECON:
		filePath = db.PathToUneconDB
		users = db.UneconUsers
	}

	// Создаем файл (если существовал - перезаписываем)
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Println("Error opening file for writing:", err)
		return
	}
	defer file.Close() // Гарантированное закрытие файла

	// Создаем буферизированного писателя для эффективной записи
	writer := bufio.NewWriter(file)

	// Перебираем всех пользователей в таблице
	users.ForEach(func(user *User) {
		// Формируем строку в формате CSV
		line := fmt.Sprintf("%d,%s,%d,%s,%s,%s,%s\n",
			user.ID(),
			user.Nickname(),
			user.YearOfBirth(),
			user.Email(),
			user.Phone(),
			user.AccessLevel(),
			user.PasswordHash(),
		)
		writer.WriteString(line) // Пишем строку в буфер
	})
	writer.Flush() // Сбрасываем буфер в файл
}

// Insert добавляет нового пользователя в указанную таблицу и файл
// Принимает:
//   - user: указатель на пользователя для добавления
//   - dbType: тип базы данных (SUAI или UNECON)
//
// Возвращает:
//   - bool: true если добавление прошло успешно
func (db *Database) Insert(user *User, dbType DBType) bool {
	var filePath string
	var isOk bool

	// Выбираем нужную таблицу и пытаемся добавить пользователя
	switch dbType {
	case SUAI:
		filePath = db.PathToSuaiDB
		isOk = db.SuaiUsers.Insert(user)
	case UNECON:
		filePath = db.PathToUneconDB
		isOk = db.UneconUsers.Insert(user)
	}

	// Если вставка в таблицу не удалась - возвращаем false
	if !isOk {
		return false
	}

	// Открываем файл для дозаписи (без перезаписи содержимого)
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening file for appending:", err)
		return false
	}
	defer file.Close()

	// Формируем строку с данными пользователя
	line := fmt.Sprintf("%d,%s,%d,%s,%s,%s,%s\n",
		user.ID(),
		user.Nickname(),
		user.YearOfBirth(),
		user.Email(),
		user.Phone(),
		user.AccessLevel(),
		user.PasswordHash(),
	)

	// Записываем строку в конец файла
	if _, err := file.WriteString(line); err != nil {
		fmt.Println("Error writing to file:", err)
		return false
	}

	return true
}

// Selection производит выборку пользователей по указанному атрибуту и значению
// Принимает:
//   - dbType: тип базы данных (SUAI или UNECON)
//   - attribute: атрибут для фильтрации (например, "email")
//   - value: искомое значение атрибута
//
// Возвращает:
//   - *Table[*User]: новая таблица с отфильтрованными пользователями
func (db *Database) Selection(dbType DBType, attribute, value string) *Table[*User] {
	switch dbType {
	case SUAI:
		return db.SuaiUsers.Selection(attribute, value) // Выборка из SUAI
	case UNECON:
		return db.UneconUsers.Selection(attribute, value) // Выборка из UNECON
	default:
		return NewTable[*User]("empty") // Возвращаем пустую таблицу для неизвестного типа
	}
}

// Intersect находит пересечение пользователей между SUAI и UNECON
// по указанному атрибуту и значению
// Принимает:
//   - attribute: атрибут для сравнения
//   - value: значение для поиска
//
// Возвращает:
//   - *Table[*User]: таблица с пользователями, найденными в обеих базах
func (db *Database) Intersect(attribute, value string) *Table[*User] {
	return db.SuaiUsers.Intersect(attribute, value, db.UneconUsers)
}

// Union объединяет пользователей из SUAI и UNECON
// Возвращает:
//   - *Table[*User]: объединенная таблица (без дубликатов)
func (db *Database) Union() *Table[*User] {
	return db.SuaiUsers.Union(db.UneconUsers)
}

// Remove удаляет пользователя по ID из указанной базы
// Принимает:
//   - id: идентификатор пользователя для удаления
//   - dbType: тип базы данных (SUAI или UNECON)
func (db *Database) Remove(id string, dbType DBType) {
	switch dbType {
	case SUAI:
		db.SuaiUsers.Remove(id)   // Удаление из SUAI
		fmt.Println(db.SuaiUsers) // Вывод текущего состояния таблицы
	case UNECON:
		db.UneconUsers.Remove(id)   // Удаление из UNECON
		fmt.Println(db.UneconUsers) // Вывод текущего состояния таблицы
	}
	// Примечание: не сохраняет изменения в файл автоматически
}

// ShowDB выводит в консоль содержимое указанной базы данных
// Принимает:
//   - dbType: тип базы данных (SUAI или UNECON)
func (db *Database) ShowDB(dbType DBType) {
	switch dbType {
	case SUAI:
		fmt.Println(db.SuaiUsers) // Печать таблицы SUAI
	case UNECON:
		fmt.Println(db.UneconUsers) // Печать таблицы UNECON
	}
}
