package database

import (
	"gorm.io/gorm"
	"prFlowers/models"
)

func AddBouquets(db *gorm.DB) error {
	var count int64

	if err := db.Model(&models.Bouquet{}).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	bouquets := []models.Bouquet{
		{
			Name: "Летний",
			Description: "Милый букетик из маленьких ромашек",
			Price: 2159,
			Image:"https://avatars.mds.yandex.net/get-mpic/5234219/img_id2207856617117364610.jpeg/orig",
			InStock: true,
		},
		{
			Name: "Осенний",
			Description: "Необычная композиция из подсолнуха и сухоцветов",
			Price: 6099,
			Image:"https://avatars.mds.yandex.net/i?id=8719d4d5872a7bf6dd85351a4a25bda0_l-4801058-images-thumbs&n=13",
			InStock: true,
		},
		{
			Name: "Зимний",
			Description: "Роскошный букет из белых пионов",
			Price: 12990,
			Image:"https://main-cdn.sbermegamarket.ru/big2/hlr-system/-17/416/033/561/221/322/100074888750b0.jpg",
			InStock: true,
		},
		{
			Name: "Весенний",
			Description: "Букет из свежих тюльпанов",
			Price: 4199,
			Image:"https://avatars.mds.yandex.net/get-mpic/12301908/2a0000018bf6aaba6193e467f48d8a9410b3/orig",
			InStock: true,
		},
		{
			Name: "Пикми",
			Description: "Нежный букет из розовых хризантем",
			Price: 3599,
			Image: "https://avatars.mds.yandex.net/get-mpic/19849098/2a0000019bd21dd0077f11dfec3519f26020/orig",
			InStock: true,
		},
		{
			Name: "Роскошь",
			Description: "Шикарный букет из красных роз",
			Price: 15990,
			Image: "https://avatars.mds.yandex.net/get-mpic/16146719/2a00000199b49b46f56cafca4f341061c13d/orig",
			InStock: true,
		},
		
	}

	return db.Transaction(func(tx *gorm.DB) error {
    for _, bouquet := range bouquets {
        err := tx.Create(&bouquet).Error

        if err != nil {
            return err
        }
    }

    return nil
})
}