package categorymodel

import (
	"go-web-native/config"
	"go-web-native/entities"
)

func GetAll() []entities.Category {
	//tangkap query
	rows, err := config.DB.Query(`select * from categories`)
	if err != nil {
		panic(err)
	}

	defer rows.Close()
	//buka semua isi table
	var categories []entities.Category

	for rows.Next() {
		var category entities.Category

		//ngebaca isi table
		err := rows.Scan(&category.Id, &category.Name, &category.CreatedAt, &category.UpdatedAt)

		if err != nil {
			panic(err)
		}

		categories = append(categories, category)

	}

	return categories
}

func Create(category entities.Category) bool {
	result, err := config.DB.Exec(
		"INSERT INTO categories (name, created_at, updated_at) VALUES (?, ?, ?)",
		category.Name, category.CreatedAt, category.UpdatedAt,
	)

	if err != nil {
		panic(err)
	}

	 lastInsertId,err:=	result.LastInsertId()
	 if err !=nil{
		panic(err)
	 }


	 return lastInsertId > 0 
}

func GetById(id string) entities.Category {
	var category entities.Category

	row := config.DB.QueryRow(
		"SELECT id, name, created_at, updated_at FROM categories WHERE id = ?",
		id,
	)

	row.Scan(
		&category.Id,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	return category
}

func Update(category entities.Category) bool {
	_, err := config.DB.Exec(
		"UPDATE categories SET name = ?, updated_at = NOW() WHERE id = ?",
		category.Name,
		category.Id,
	)

	if err != nil {
		return false
	}

	return true
}


func Delete(id uint) bool {
	_, err := config.DB.Exec(
		"DELETE FROM categories WHERE id = ?",
		id,
	)

	if err != nil {
		return false
	}

	return true
}
