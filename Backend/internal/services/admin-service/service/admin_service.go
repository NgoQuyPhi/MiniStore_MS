package admin_service

import (
	admin_models "MS-MS/internal/services/admin-service/models"
	admin_repo "MS-MS/internal/services/admin-service/repo"
	auth_models "MS-MS/internal/services/auth-service/models"
	"MS-MS/internal/services/order-service/models"
	product_models "MS-MS/internal/services/product-service/models"
	user_models "MS-MS/internal/services/user-service/model"

	"fmt"
	"time"
)

func GetRevenueByDay(Time admin_models.DateTime) (float32, string) {
	var DateString = fmt.Sprintf("%d-%02d-%02d", Time.Year, Time.Month, Time.Day)

	var TotalRevenue float32

	var err string

	TotalRevenue, err = admin_repo.GetRevenueByDay(DateString)

	return TotalRevenue, err
}

func GetNewOrderByDay(Time admin_models.DateTime) (int, string) {
	var DateString = fmt.Sprintf("%d-%02d-%02d", Time.Year, Time.Month, Time.Day)

	var CountOrder int64

	var err string

	CountOrder, err = admin_repo.GetNewOrderByDay(DateString)

	return int(CountOrder), err

}

func GetNewUserByDay(Time admin_models.DateTime) (int, string) {
	var DateString = fmt.Sprintf("%d-%02d-%02d", Time.Year, Time.Month, Time.Day)

	var CountUser int64

	var err string

	CountUser, err = admin_repo.GetNewGetNewUserByDay(DateString)

	return int(CountUser), err

}

func GetPendingOrder() (int, string) {

	var CountOrder int64

	var err string

	CountOrder, err = admin_repo.GetPendingOrder()

	return int(CountOrder), err

}

func GetListPendingOrder() ([]models.DonHang, string) {
	var ListPendingOrder []models.DonHang
	var Err string

	ListPendingOrder, Err = admin_repo.GetListPendingOrder()

	return ListPendingOrder, Err
}

func GetRevenueChart() (map[string]float32, []string) {
	RevenueChart := make(map[string]float32)
	var Now time.Time
	Now = time.Now()
	var Err []string
	var err string
	for i := 0; i > -7; i-- {
		RevenueChart[Now.AddDate(0, 0, i).Weekday().String()], err = GetRevenueByDay(admin_models.DateTime{
			Day:   time.Now().Day() + i,
			Month: int(time.Now().Month()),
			Year:  uint16(time.Now().Year()),
		})

		if err != "" {
			Err = append(Err, err)
		}
	}

	return RevenueChart, Err
}

func GetListHotSale(Time admin_models.DateTime) ([]product_models.HotSale, string) {
	var DateString = fmt.Sprintf("%d-%02d-%02d", Time.Year, Time.Month, Time.Day)

	var ListHotSale []product_models.HotSale

	var err string

	ListHotSale, err = admin_repo.GetListHotSale(DateString)

	return ListHotSale, err
}

func GetAllProduct() ([]product_models.AdminGetAllProduct, string) {
	var Product []product_models.AdminGetAllProduct

	var Err string

	Product, Err = admin_repo.GetAllProduct()

	return Product, Err
}

func GetAllOrder() ([]models.AdminAllOrder, string) {
	var Order []models.AdminAllOrder

	var Err string

	Order, Err = admin_repo.GetAllOrder()

	return Order, Err
}

func GetAllUser() ([]user_models.AdminGetAllUser, string) {
	var AllUser []user_models.AdminGetAllUser

	var Err string

	AllUser, Err = admin_repo.GetAllUser()

	return AllUser, Err
}

func DeleteProduct(id int) string {
	var Err string

	Err = admin_repo.DeleteProduct(id)

	return Err
}

func UpdateOrderStatus(madon, status string) string {
	var Err string

	Err = admin_repo.ChangeOrderStatus(madon, status)

	return Err
}

func GetOrderDetailByCode(madon string) (models.OrderDetailByAdmin, string) {
	var Res models.OrderDetailByAdmin

	var Err string

	Res, Err = admin_repo.GetOrderDetailByCode(madon)

	return Res, Err

}

func GetOrderByCode(madon string) (models.AdminAllOrder, string) {
	var Res models.AdminAllOrder

	var Err string

	Res, Err = admin_repo.GetOrderByCode(madon)

	return Res, Err
}

func LockUser(userid int, status string) string {
	var Err string

	Err = admin_repo.LockUser(userid, status)

	return Err
}

func SaveImage(ma_sp, filename string) string {
	var Err string

	Err = admin_repo.SaveImage(ma_sp, filename)

	return Err
}

func AdminLogin(info auth_models.LoginForm) (auth_models.User, string) {
	Res, Err := admin_repo.AdminLogin(info)

	if Err != "" {
		return auth_models.User{}, Err
	}

	if Res.VaiTro == "USER" {
		Err = "Tài khoản không được cấp quyền để truy cập trang này!"
		return auth_models.User{}, Err
	}

	return Res, Err
}

func GetDailyRevenue(from, to string) ([]admin_models.DailyRevenue, string) {
	var rawresult []admin_models.DailyRevenueRaw
	var Err string

	rawresult, Err = admin_repo.GetDailyRevenue(from, to)

	var results []admin_models.DailyRevenue
	for _, r := range rawresult {
		results = append(results, admin_models.DailyRevenue{
			Ngay:         r.Ngay.Format("02-01"), // chỉ lấy yyyy-mm-dd
			TongSoDon:    r.TongSoDon,
			TongDoanhThu: r.TongDoanhThu,
		})
	}

	return results, Err
}

func GetMonthRevenue(month, year int16) ([]admin_models.DailyRevenue, string) {
	var rawresult []admin_models.DailyRevenueRaw
	var Err string
	var from, to string

	monthDays := map[int]int{
		1:  31,
		2:  28,
		3:  31,
		4:  30,
		5:  31,
		6:  30,
		7:  31,
		8:  31,
		9:  30,
		10: 31,
		11: 30,
		12: 31,
	}

	if year == int16(time.Now().Year()) && month == int16(time.Now().Month()) {
		from = FormatDate(year, month, 1)
		to = FormatDate(year, month, int16(time.Now().Day()))
	} else {
		from = FormatDate(year, month, 1)
		to = FormatDate(year, month, int16(monthDays[int(month)]))
	}

	rawresult, Err = admin_repo.GetDailyRevenue(from, to)

	var results []admin_models.DailyRevenue
	for _, r := range rawresult {
		results = append(results, admin_models.DailyRevenue{
			Ngay:         r.Ngay.Format("02-01"), // chỉ lấy yyyy-mm-dd
			TongSoDon:    r.TongSoDon,
			TongDoanhThu: r.TongDoanhThu,
		})
	}

	return results, Err
}

func GetYearRevenue(year int16) ([]admin_models.DailyRevenue, string) {
	var rawresult []admin_models.DailyRevenueRaw
	var Err string
	var from, to string

	if year == int16(time.Now().Year()) {
		from = FormatDate(year, 1, 1)
		to = FormatDate(year, int16(time.Now().Month()), int16(time.Now().Day()))
	} else {
		from = FormatDate(year, 1, 1)
		to = FormatDate(year, 12, 31)
	}

	rawresult, Err = admin_repo.GetDailyRevenue(from, to)

	var results []admin_models.DailyRevenue
	for _, r := range rawresult {
		results = append(results, admin_models.DailyRevenue{
			Ngay:         r.Ngay.Format("2006-01-02"), // chỉ lấy yyyy-mm-dd
			TongSoDon:    r.TongSoDon,
			TongDoanhThu: r.TongDoanhThu,
		})
	}

	return results, Err
}

func FormatDate(year, month, day int16) string {
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

func DeleteOrder(madon string) (bool, string) {
	return admin_repo.DeleteOrder(madon)
}

func UpdateOrderPayMethod(madon, method string) string {
	var Err string

	Err = admin_repo.ChangeOrderPayMethod(madon, method)

	return Err
}
