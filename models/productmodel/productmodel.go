package productmodel

import (
	"go-web-native/config"
	"go-web-native/entities"
	"time"
)

func GetAll() []entities.Product {
	rows, err := config.DB.Query(`
		SELECT products.id,products.name,categories.name as category_name,products.stock,products.description,products.created_at,products.updated_at from products join categories on products.category_id = categories.id
	`)

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	var products []entities.Product
	for rows.Next() {

		var product entities.Product
		err := rows.Scan(
			&product.Id,
			&product.Name,
			&product.Category.Name,
			&product.Stock,
			&product.Description,
			&product.CreatedAt,
			&product.UpdatedAt,
		)

		if err != nil {
			panic(err)
		}

		products = append(products, product)
	}
return products
}

func Create(product entities.Product) bool {
	result, err := config.DB.Exec(
		`INSERT INTO products (name, category_id, stock, description, created_at, updated_at) 
		 VALUES (?, ?, ?, ?, ?, ?)`,
		product.Name,
		product.CategoryID,
		product.Stock,
		product.Description,
		product.CreatedAt,
		product.UpdatedAt,
	)

	if err != nil {
		panic(err)
	}

	lastInsertId, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}

	return lastInsertId > 0
}

// GetById → ambil produk berdasarkan ID
func GetById(id string) entities.Product {
    var product entities.Product
    var categoryName string

    row := config.DB.QueryRow(`
        SELECT p.id, p.name, p.category_id, c.name AS category_name, p.stock, p.description, p.created_at, p.updated_at
        FROM products p
        JOIN categories c ON p.category_id = c.id
        WHERE p.id = ?
    `, id)

    err := row.Scan(
        &product.Id,
        &product.Name,
        &product.CategoryID,  // simpan ID kategori
        &categoryName,        // simpan nama kategori di variabel string
        &product.Stock,
        &product.Description,
        &product.CreatedAt,
        &product.UpdatedAt,
    )
    if err != nil {
        panic(err)
    }

    // assign ke struct Category
    product.Category = entities.Category{
        Id:   product.CategoryID,
        Name: categoryName,
    }

    return product
}


// Update → edit data produk
func Update(product entities.Product) bool {
	_, err := config.DB.Exec(
		`UPDATE products SET name = ?, category_id = ?, stock = ?, description = ?, updated_at = ? WHERE id = ?`,
		product.Name,
		product.CategoryID,
		product.Stock,
		product.Description,
		time.Now(),
		product.Id,
	)
	if err != nil {
		return false
	}

	return true
}

// Delete → hapus produk
func Delete(id uint) bool {
	_, err := config.DB.Exec(
		"DELETE FROM products WHERE id = ?",
		id,
	)

	if err != nil {
		return false
	}

	return true
}
