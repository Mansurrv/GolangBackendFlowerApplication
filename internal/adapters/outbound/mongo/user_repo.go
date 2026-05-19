package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/admin"
	"FlowerApplication/internal/usecase/user"
	"FlowerApplication/internal/usecase/florist"
	"FlowerApplication/internal/usecase/errs"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepository struct {
	col *mongo.Collection
}

func NewUserRepository(col *mongo.Collection) *UserRepository {
	return &UserRepository{col: col}
}

type userDoc struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Name         string             `bson:"name,omitempty"`
	Email        string             `bson:"email,omitempty"`
	Password     string             `bson:"password,omitempty"`
	Role         string             `bson:"role,omitempty"`
	City         string             `bson:"city,omitempty"`
	Phone        string             `bson:"phone,omitempty"`
	ShopName     string             `bson:"shopName,omitempty"`
	Address      string             `bson:"address,omitempty"`
	Description  string             `bson:"description,omitempty"`
	Status       string             `bson:"status,omitempty"`
	ProfileImage string             `bson:"profileImage,omitempty"`
	LastActivity *time.Time         `bson:"lastActivity,omitempty"`
	VehicleType  string             `bson:"vehicleType,omitempty"`
	Rating       float64            `bson:"rating,omitempty"`
	TotalReviews int                `bson:"totalReviews,omitempty"`
	CreatedAt    time.Time          `bson:"createdAt,omitempty"`
	UpdatedAt    time.Time          `bson:"updatedAt,omitempty"`
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	var doc userDoc
	err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errs.ErrNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:           doc.ID.Hex(),
		Name:         doc.Name,
		Email:        doc.Email,
		PasswordHash: doc.Password,
		Role:         domain.UserRole(doc.Role),
		City:         doc.City,
		Phone:        doc.Phone,
		ShopName:     doc.ShopName,
		Address:      doc.Address,
		Description:  doc.Description,
		Status:       doc.Status,
		ProfileImage: doc.ProfileImage,
		LastActivity: doc.LastActivity,
		VehicleType:  doc.VehicleType,
		Rating:       doc.Rating,
		TotalReviews: doc.TotalReviews,
		CreatedAt:    doc.CreatedAt,
		UpdatedAt:    doc.UpdatedAt,
	}, nil
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (string, error) {
	doc := userDoc{
		Name:         user.Name,
		Email:        user.Email,
		Password:     user.PasswordHash,
		Role:         string(user.Role),
		City:         user.City,
		Phone:        user.Phone,
		ShopName:     user.ShopName,
		Address:      user.Address,
		Description:  user.Description,
		Status:       user.Status,
		ProfileImage: user.ProfileImage,
		LastActivity: user.LastActivity,
		VehicleType:  user.VehicleType,
		Rating:       user.Rating,
		TotalReviews: user.TotalReviews,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
	res, err := r.col.InsertOne(ctx, doc)
	if err != nil {
		return "", err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		return oid.Hex(), nil
	}
	if hexer, ok := res.InsertedID.(interface{ Hex() string }); ok {
		return hexer.Hex(), nil
	}
	return "", nil
}

func (r *UserRepository) UpdatePasswordByEmail(ctx context.Context, email string, passwordHash string, updatedAt time.Time) error {
	res, err := r.col.UpdateOne(ctx, bson.M{"email": email}, bson.M{
		"$set": bson.M{
			"password":  passwordHash,
			"updatedAt": updatedAt,
		},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return domain.User{}, errs.ErrValidation
	}
	var doc userDoc
	err = r.col.FindOne(ctx, bson.M{"_id": oid}, options.FindOne().SetProjection(bson.M{"password": 0})).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errs.ErrNotFound
		}
		return domain.User{}, err
	}
	u, _ := r.FindByEmail(ctx, doc.Email) // reuse mapper with password, then blank it
	u.PasswordHash = ""
	return u, nil
}

func (r *UserRepository) List(ctx context.Context, q user.ListQuery) ([]domain.User, error) {
	filter := bson.M{}
	if q.Role != "" {
		filter["role"] = q.Role
	} else if q.Q == "" && q.Email == "" {
		filter["role"] = "user"
	}
	if q.Q != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": q.Q, "$options": "i"}},
			{"email": bson.M{"$regex": q.Q, "$options": "i"}},
		}
	} else if q.Email != "" {
		filter["email"] = bson.M{"$regex": q.Email, "$options": "i"}
	}

	opts := buildFindOptions(q.Sort, "-createdAt", q.Fields)
	if q.Fields == "" {
		opts.SetProjection(bson.M{"password": 0})
	}

	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []userDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.User{
			ID:           d.ID.Hex(),
			Name:         d.Name,
			Email:        d.Email,
			Role:         domain.UserRole(d.Role),
			City:         d.City,
			Phone:        d.Phone,
			ShopName:     d.ShopName,
			Address:      d.Address,
			Description:  d.Description,
			Status:       d.Status,
			ProfileImage: d.ProfileImage,
			LastActivity: d.LastActivity,
			VehicleType:  d.VehicleType,
			Rating:       d.Rating,
			TotalReviews: d.TotalReviews,
			CreatedAt:    d.CreatedAt,
			UpdatedAt:    d.UpdatedAt,
		})
	}
	return out, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id string, patch user.ProfilePatch) (domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return domain.User{}, errs.ErrValidation
	}
	updates := bson.M{}
	if patch.Name != nil {
		updates["name"] = *patch.Name
	}
	if patch.City != nil {
		updates["city"] = *patch.City
	}
	if patch.Phone != nil {
		updates["phone"] = *patch.Phone
	}
	updates["updatedAt"] = time.Now()

	var doc userDoc
	err = r.col.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": updates},
		options.FindOneAndUpdate().SetReturnDocument(options.After).SetProjection(bson.M{"password": 0}),
	).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errs.ErrNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:          doc.ID.Hex(),
		Name:        doc.Name,
		Email:       doc.Email,
		Role:        domain.UserRole(doc.Role),
		City:        doc.City,
		Phone:       doc.Phone,
		ShopName:    doc.ShopName,
		Address:     doc.Address,
		Description: doc.Description,
		Status:      doc.Status,
		Rating:      doc.Rating,
		TotalReviews: doc.TotalReviews,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}

func (r *UserRepository) AdminList(ctx context.Context, q admin.ListQuery) ([]domain.User, error) {
	filter := bson.M{}
	if q.Role != "" {
		filter["role"] = q.Role
	} else {
		filter["role"] = bson.M{"$ne": "admin"}
	}
	if q.Status != "" {
		filter["status"] = q.Status
	}
	if q.Q != "" {
		filter["$or"] = []bson.M{
			{"name": bson.M{"$regex": q.Q, "$options": "i"}},
			{"email": bson.M{"$regex": q.Q, "$options": "i"}},
			{"phone": bson.M{"$regex": q.Q, "$options": "i"}},
			{"shopName": bson.M{"$regex": q.Q, "$options": "i"}},
		}
	}

	opts := buildFindOptions(q.Sort, "-createdAt", q.Fields)
	if q.Fields == "" {
		opts.SetProjection(bson.M{"password": 0})
	}
	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var docs []userDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(docs))
	for _, d := range docs {
		out = append(out, domain.User{
			ID:           d.ID.Hex(),
			Name:         d.Name,
			Email:        d.Email,
			Role:         domain.UserRole(d.Role),
			City:         d.City,
			Phone:        d.Phone,
			ShopName:     d.ShopName,
			Address:      d.Address,
			Description:  d.Description,
			Status:       d.Status,
			ProfileImage: d.ProfileImage,
			LastActivity: d.LastActivity,
			VehicleType:  d.VehicleType,
			Rating:       d.Rating,
			TotalReviews: d.TotalReviews,
			CreatedAt:    d.CreatedAt,
			UpdatedAt:    d.UpdatedAt,
		})
	}
	return out, nil
}

func (r *UserRepository) AdminUpdate(ctx context.Context, id string, updates map[string]any) (domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return domain.User{}, errs.ErrValidation
	}
	var doc userDoc
	err = r.col.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": updates},
		options.FindOneAndUpdate().SetReturnDocument(options.After).SetProjection(bson.M{"password": 0}),
	).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errs.ErrNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:           doc.ID.Hex(),
		Name:         doc.Name,
		Email:        doc.Email,
		Role:         domain.UserRole(doc.Role),
		City:         doc.City,
		Phone:        doc.Phone,
		ShopName:     doc.ShopName,
		Address:      doc.Address,
		Description:  doc.Description,
		Status:       doc.Status,
		ProfileImage: doc.ProfileImage,
		LastActivity: doc.LastActivity,
		VehicleType:  doc.VehicleType,
		Rating:       doc.Rating,
		TotalReviews: doc.TotalReviews,
		CreatedAt:    doc.CreatedAt,
		UpdatedAt:    doc.UpdatedAt,
	}, nil
}

func (r *UserRepository) DeleteByID(ctx context.Context, id string) (bool, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return false, errs.ErrValidation
	}
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

func (r *UserRepository) UpdateFloristProfile(ctx context.Context, id string, patch florist.ProfilePatch) (domain.User, error) {
	oid, err := primitive.ObjectIDFromHex(strings.TrimSpace(id))
	if err != nil {
		return domain.User{}, errs.ErrValidation
	}
	updates := bson.M{}
	if patch.ShopName != nil {
		updates["shopName"] = strings.TrimSpace(*patch.ShopName)
	}
	if patch.Phone != nil {
		updates["phone"] = strings.TrimSpace(*patch.Phone)
	}
	if patch.Address != nil {
		updates["address"] = strings.TrimSpace(*patch.Address)
	}
	if patch.Description != nil {
		updates["description"] = strings.TrimSpace(*patch.Description)
	}
	updates["updatedAt"] = time.Now()

	var doc userDoc
	err = r.col.FindOneAndUpdate(ctx, bson.M{"_id": oid}, bson.M{"$set": updates},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, errs.ErrNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:           doc.ID.Hex(),
		Name:         doc.Name,
		Email:        doc.Email,
		Role:         domain.UserRole(doc.Role),
		City:         doc.City,
		Phone:        doc.Phone,
		ShopName:     doc.ShopName,
		Address:      doc.Address,
		Description:  doc.Description,
		Status:       doc.Status,
		Rating:       doc.Rating,
		TotalReviews: doc.TotalReviews,
		CreatedAt:    doc.CreatedAt,
		UpdatedAt:    doc.UpdatedAt,
	}, nil
}
