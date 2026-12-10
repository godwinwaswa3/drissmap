package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type PropertyHandler struct {
	DB *sql.DB
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func queryInt(r *http.Request, key string, fallback, minimum, maximum int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil || n < minimum || n > maximum {
		return 0, fmt.Errorf("invalid %s", key)
	}

	return n, nil
}

func queryPrice(r *http.Request, key string) (float64, bool, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return 0, false, nil
	}

	n, err := strconv.ParseFloat(value, 64)
	if err != nil || n < 0 {
		return 0, false, fmt.Errorf("invalid %s", key)
	}

	return n, true, nil
}

func (h *PropertyHandler) List(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()

	page, err := queryInt(r, "page", 1, 1, 1000000)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}

	limit, err := queryInt(r, "limit", 12, 1, 50)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}

	conditions := []string{"p.status = 'active'"}
	args := []any{}

	addFilter := func(column, value string) {
		if value != "" {
			conditions = append(conditions, column+" = ?")
			args = append(args, value)
		}
	}

	listingType := strings.ToLower(params.Get("listing_type"))
	if listingType != "" && listingType != "rent" && listingType != "sale" {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "listing_type must be rent or sale"})
		return
	}

	addFilter("p.listing_type", listingType)
	addFilter("p.county", params.Get("county"))
	addFilter("p.town", params.Get("town"))
	addFilter("p.property_type", params.Get("property_type"))

	if bedrooms := params.Get("bedrooms"); bedrooms != "" {
		n, err := strconv.Atoi(bedrooms)
		if err != nil || n < 0 {
			respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "invalid bedrooms"})
			return
		}
		conditions = append(conditions, "p.bedrooms >= ?")
		args = append(args, n)
	}

	minPrice, hasMin, err := queryPrice(r, "min_price")
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}
	if hasMin {
		conditions = append(conditions, "p.price >= ?")
		args = append(args, minPrice)
	}

	maxPrice, hasMax, err := queryPrice(r, "max_price")
	if err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": err.Error()})
		return
	}
	if hasMax {
		conditions = append(conditions, "p.price <= ?")
		args = append(args, maxPrice)
	}

	if hasMin && hasMax && minPrice > maxPrice {
		respondJSON(w, http.StatusBadRequest, map[string]any{"success": false, "error": "min_price cannot exceed max_price"})
		return
	}

	if search := strings.TrimSpace(params.Get("search")); search != "" {
		conditions = append(conditions, "(p.title LIKE ? OR p.description LIKE ? OR p.town LIKE ? OR p.neighborhood LIKE ? OR p.county LIKE ?)")
		pattern := "%" + search + "%"
		for i := 0; i < 5; i++ {
			args = append(args, pattern)
		}
	}

	where := strings.Join(conditions, " AND ")

	var total int
	countQuery := "SELECT COUNT(*) FROM properties p WHERE " + where
	if err := h.DB.QueryRowContext(r.Context(), countQuery, args...).Scan(&total); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "could not count properties"})
		return
	}

	offset := (page - 1) * limit
	listArgs := append(append([]any{}, args...), limit, offset)

	listQuery := `
		SELECT
			p.id, p.title, p.description, p.property_type,
			p.listing_type, p.price, p.currency, p.bedrooms,
			p.bathrooms, p.area_sqm, p.county, p.town,
			p.neighborhood, p.latitude, p.longitude,
			p.furnished, p.parking_spaces,
			(
				SELECT pi.image_url
				FROM property_images pi
				WHERE pi.property_id = p.id
				ORDER BY pi.is_primary DESC, pi.sort_order ASC, pi.id ASC
				LIMIT 1
			) AS image_url,
			p.created_at
		FROM properties p
		WHERE ` + where + `
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT ? OFFSET ?`

	rows, err := h.DB.QueryContext(r.Context(), listQuery, listArgs...)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "could not retrieve properties"})
		return
	}
	defer rows.Close()

	properties := make([]map[string]any, 0)

	for rows.Next() {
		var (
			id            uint64
			title         string
			description   sql.NullString
			propertyType  string
			listingType   string
			price         float64
			currency      string
			bedrooms      int
			bathrooms     int
			area          sql.NullFloat64
			county        string
			town          string
			neighborhood  sql.NullString
			latitude      sql.NullFloat64
			longitude     sql.NullFloat64
			furnished     bool
			parkingSpaces int
			imageURL      sql.NullString
			createdAt     any
		)

		err := rows.Scan(
			&id, &title, &description, &propertyType,
			&listingType, &price, &currency, &bedrooms,
			&bathrooms, &area, &county, &town,
			&neighborhood, &latitude, &longitude,
			&furnished, &parkingSpaces, &imageURL, &createdAt,
		)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "could not read property"})
			return
		}

		properties = append(properties, map[string]any{
			"id":             id,
			"title":          title,
			"description":    description,
			"property_type":  propertyType,
			"listing_type":   listingType,
			"price":          price,
			"currency":       currency,
			"bedrooms":       bedrooms,
			"bathrooms":      bathrooms,
			"area_sqm":       area,
			"county":         county,
			"town":           town,
			"neighborhood":   neighborhood,
			"latitude":       latitude,
			"longitude":      longitude,
			"furnished":      furnished,
			"parking_spaces": parkingSpaces,
			"image_url":      imageURL,
			"created_at":     createdAt,
		})
	}

	if err := rows.Err(); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{"success": false, "error": "property query failed"})
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    properties,
		"pagination": map[string]any{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + limit - 1) / limit,
		},
	})
}

// Get returns one active property with its complete image gallery and amenities.
func (h *PropertyHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"error":   "invalid property ID",
		})
		return
	}

	var (
		propertyID    uint64
		ownerID       uint64
		title         string
		description   sql.NullString
		propertyType  string
		listingType   string
		price         float64
		currency      string
		bedrooms      int
		bathrooms     int
		area          sql.NullFloat64
		county        string
		town          string
		neighborhood  sql.NullString
		address       sql.NullString
		latitude      sql.NullFloat64
		longitude     sql.NullFloat64
		furnished     bool
		parkingSpaces int
		createdAt     any
		updatedAt     any
	)

	err = h.DB.QueryRowContext(r.Context(), `
		SELECT id, owner_id, title, description, property_type,
		       listing_type, price, currency, bedrooms, bathrooms,
		       area_sqm, county, town, neighborhood, address,
		       latitude, longitude, furnished, parking_spaces,
		       created_at, updated_at
		FROM properties
		WHERE id = ? AND status = 'active'
	`, id).Scan(
		&propertyID, &ownerID, &title, &description, &propertyType,
		&listingType, &price, &currency, &bedrooms, &bathrooms,
		&area, &county, &town, &neighborhood, &address,
		&latitude, &longitude, &furnished, &parkingSpaces,
		&createdAt, &updatedAt,
	)

	if err == sql.ErrNoRows {
		respondJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"error":   "property not found",
		})
		return
	}

	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not retrieve property",
		})
		return
	}

	property := map[string]any{
		"id":             propertyID,
		"owner_id":       ownerID,
		"title":          title,
		"description":    nullableString(description),
		"property_type":  propertyType,
		"listing_type":   listingType,
		"price":          price,
		"currency":       currency,
		"bedrooms":       bedrooms,
		"bathrooms":      bathrooms,
		"area_sqm":       nullableFloat(area),
		"county":         county,
		"town":           town,
		"neighborhood":   nullableString(neighborhood),
		"address":        nullableString(address),
		"latitude":       nullableFloat(latitude),
		"longitude":      nullableFloat(longitude),
		"furnished":      furnished,
		"parking_spaces": parkingSpaces,
		"created_at":     createdAt,
		"updated_at":     updatedAt,
	}

	imageRows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, image_url, is_primary, sort_order
		FROM property_images
		WHERE property_id = ?
		ORDER BY is_primary DESC, sort_order ASC, id ASC
	`, propertyID)

	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not retrieve property images",
		})
		return
	}

	images := make([]map[string]any, 0)

	for imageRows.Next() {
		var imageID uint64
		var imageURL string
		var isPrimary bool
		var sortOrder int

		if err := imageRows.Scan(&imageID, &imageURL, &isPrimary, &sortOrder); err != nil {
			imageRows.Close()
			respondJSON(w, http.StatusInternalServerError, map[string]any{
				"success": false,
				"error":   "could not read property images",
			})
			return
		}

		images = append(images, map[string]any{
			"id":         imageID,
			"image_url":  imageURL,
			"is_primary": isPrimary,
			"sort_order": sortOrder,
		})
	}

	if err := imageRows.Err(); err != nil {
		imageRows.Close()
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "property image query failed",
		})
		return
	}
	imageRows.Close()

	amenityRows, err := h.DB.QueryContext(r.Context(), `
		SELECT a.id, a.name, a.slug
		FROM amenities a
		INNER JOIN property_amenities pa ON pa.amenity_id = a.id
		WHERE pa.property_id = ?
		ORDER BY a.name ASC
	`, propertyID)

	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "could not retrieve property amenities",
		})
		return
	}

	amenities := make([]map[string]any, 0)

	for amenityRows.Next() {
		var amenityID uint64
		var name, slug string

		if err := amenityRows.Scan(&amenityID, &name, &slug); err != nil {
			amenityRows.Close()
			respondJSON(w, http.StatusInternalServerError, map[string]any{
				"success": false,
				"error":   "could not read property amenities",
			})
			return
		}

		amenities = append(amenities, map[string]any{
			"id":   amenityID,
			"name": name,
			"slug": slug,
		})
	}

	if err := amenityRows.Err(); err != nil {
		amenityRows.Close()
		respondJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"error":   "property amenity query failed",
		})
		return
	}
	amenityRows.Close()

	property["images"] = images
	property["amenities"] = amenities

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    property,
	})
}

func nullableString(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullableFloat(value sql.NullFloat64) any {
	if !value.Valid {
		return nil
	}
	return value.Float64
}
