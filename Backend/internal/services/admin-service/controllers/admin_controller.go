package admin_controllers

import (
	configdb "MS-MS/config/database"
	configredis "MS-MS/config/redis"
	admin_models "MS-MS/internal/services/admin-service/models"
	admin_repo "MS-MS/internal/services/admin-service/repo"
	admin_service "MS-MS/internal/services/admin-service/service"
	auth_models "MS-MS/internal/services/auth-service/models"
	"MS-MS/internal/services/order-service/models"
	product_models "MS-MS/internal/services/product-service/models"
	"fmt"
	"log"
	"strconv"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func DashboardSummary(c *gin.Context) {
	today := admin_models.DateTime{
		Day:   time.Now().Day(),
		Month: int(time.Now().Month()),
		Year:  uint16(time.Now().Year()),
	}

	var ErrSummary []string

	Stat, StatErr := StatsCal()
	ErrSummary = append(ErrSummary, StatErr...)

	RevenueChartData, RevenueChartErr := admin_service.GetRevenueChart()

	ErrSummary = append(ErrSummary, RevenueChartErr...)

	ListPendingOrder, ListPendingOrderErr := admin_service.GetListPendingOrder()

	ErrSummary = append(ErrSummary, ListPendingOrderErr)

	ListHotSale, ListHotSaleErr := admin_service.GetListHotSale(today)

	ErrSummary = append(ErrSummary, ListHotSaleErr)

	c.JSON(200, gin.H{
		"status":        "success",
		"error":         ErrSummary,
		"stats":         Stat,
		"chart":         RevenueChartData,
		"pending_order": ListPendingOrder,
		"hot_sale":      ListHotSale,
	})

}

func StatsCal() (admin_models.Stats, []string) {
	var Stat admin_models.Stats

	var YesterdayRevenue float32
	var YesterdayOrderCount int
	var YesterdayUserCount int
	var ErrSummary []string
	var Error string

	Now := time.Now()
	Yesterday := Now.AddDate(0, 0, -1)

	today := admin_models.DateTime{
		Day:   Now.Day(),
		Month: int(Now.Month()),
		Year:  uint16(Now.Year()),
	}
	yesterday := admin_models.DateTime{
		Day:   Yesterday.Day(),
		Month: int(Yesterday.Month()),
		Year:  uint16(Yesterday.Year()),
	}

	Stat.RevenueToday, Error = admin_service.GetRevenueByDay(today)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	YesterdayRevenue, Error = admin_service.GetRevenueByDay(yesterday)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.RevenueChange, Error = RevenueChange(Stat.RevenueToday, YesterdayRevenue)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.NewOrders, Error = admin_service.GetNewOrderByDay(today)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	YesterdayOrderCount, Error = admin_service.GetNewOrderByDay(yesterday)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.OrdersChange, Error = OrderChange(Stat.NewOrders, YesterdayOrderCount)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.NewCustomers, Error = admin_service.GetNewUserByDay(today)

	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	YesterdayUserCount, Error = admin_service.GetNewUserByDay(yesterday)

	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.CustomersChange, Error = UserChange(Stat.NewCustomers, YesterdayUserCount)
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	Stat.PendingOrders, Error = admin_service.GetPendingOrder()
	if Error != "" {
		ErrSummary = append(ErrSummary, Error)
	}

	return Stat, ErrSummary
}

func RevenueChange(thisDay, thatDay float32) (float32, string) {
	var change float32

	if thisDay == 0 || thatDay == 0 {
		err := ("Không có đủ dữ liệu để so sánh doanh thu!")
		return 0, err
	}
	change = 1 - thisDay/thatDay
	return change, ""

}

func OrderChange(thisDay, thatDay int) (float32, string) {
	var change float32
	if thatDay == 0 {
		return 0, "Khong The Thong Ke So Don Hang Thay Doi"
	}
	change = 1 - float32(thisDay)/float32(thatDay)

	return change, ""

}

func UserChange(thisDay, thatDay int) (float32, string) {
	var change float32
	if thisDay == 0 || thatDay == 0 {
		return 0, "Khong The Thong Ke So Khach Hang Thay Doi"
	}
	change = float32(thisDay) / float32(thatDay)
	return change, ""

}

func GetAllProduct(c *gin.Context) {
	product, err := admin_service.GetAllProduct()

	cate, err := admin_repo.GetAllCate()

	if err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Lấy thông tin sản phẩm thành công",
		"product": product,
		"cate":    cate,
	})
}
func GetAllOrder(c *gin.Context) {
	order, err := admin_service.GetAllOrder()

	if err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  err,
		})
		return

	}
	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Lấy thông tin đơn hàng thành công!",
		"order":   order,
	})
}

func GetAllUser(c *gin.Context) {
	user, err := admin_service.GetAllUser()

	if err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Lấy thông tin người dùng thành công!",
		"user":    user,
	})
}

func DeleteProduct(c *gin.Context) {
	var ProductInfo struct {
		ID int `json:"id"`
	}

	var Err string

	err := c.ShouldBind(&ProductInfo)

	if err != nil {
		Err = "Không tìm thấy sản phẩm cần xóa"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Err = admin_service.DeleteProduct(ProductInfo.ID)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Sản phẩm được xóa thành công",
	})

}

func ChangeOrderStatus(c *gin.Context) {

	var ChangeStatus struct {
		MaDon  string `json:"ma_don"`
		Status string `json:"trang_thai"`
	}

	var Err string

	err := c.ShouldBind(&ChangeStatus)

	if err != nil {
		Err = "Dữ liệu đầu vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Err = admin_service.UpdateOrderStatus(ChangeStatus.MaDon, ChangeStatus.Status)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Thay đổi trạng thái thành công",
	})

}

func GetOrderDetailByCode(c *gin.Context) {
	var input string

	var Err string

	var res models.OrderDetailByAdmin

	input = c.Param("ma_don")

	if input == "" {
		Err = "dữ liệu đầu vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	res, Err = admin_service.GetOrderDetailByCode(input)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status":       "failed",
			"error":        Err,
			"order_detail": res,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":       "success",
		"order_detail": res,
	})

}

func GetOrderByCode(c *gin.Context) {
	var input string

	var Err string

	var res models.AdminAllOrder

	input = c.Param("ma_don")

	if input == "" {
		Err = "dữ liệu đầu vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	res, Err = admin_service.GetOrderByCode(input)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "success",
		"order":  res,
	})

}

func LockUser(c *gin.Context) {
	var input struct {
		NguoidungID int    `json:"nguoi_dung_id"`
		TrangThai   string `json:"trang_thai"`
	}

	var Err string

	err := c.ShouldBindJSON(&input)

	if err != nil {
		Err = "Dữ liệu đầu vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Err = admin_service.LockUser(input.NguoidungID, input.TrangThai)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Thay đổi trạng thái người dùng thành công",
	})
}

func UpdateProduct(c *gin.Context) {

	var Err string

	var Pd product_models.SanPhamPost
	var err error

	Pd.TenSP = c.PostForm("ten_sp")
	giabanstr := c.PostForm("gia_ban")
	Pd.GiaBan, err = strconv.ParseFloat(giabanstr, 64)
	if err != nil {
		log.Print(err, "giaban")
		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	danhmuc64, err := strconv.ParseInt(c.PostForm("danh_muc_id"), 10, 8)

	if err != nil {
		log.Print(err, "danhmuc")
		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Pd.DanhMucID = int(danhmuc64)

	Pd.TrangThai = c.PostForm("trang_thai")

	Pd.DonVi = c.PostForm("don_vi")

	Pd.MoTa = c.PostForm("mo_ta")
	Pd.MaSP = c.PostForm("ma_sp")

	if Pd.MaSP == "" {
		log.Print(err, "masp")
		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}
	file, err := c.FormFile("image")

	if file != nil {
		if err != nil {
			Err = "Không thể lưu ảnh"
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "failed",
				"error":  Err,
			})
			return
		}
		Err = admin_service.SaveImage(Pd.MaSP, file.Filename)

		if Err != "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "failed",
				"error":  Err,
			})
			return
		}

		savePath := "C:\\Users\\ngoqu\\Mini-Store_MS\\Backend\\config\\image\\" + file.Filename
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			Err = "Không thể lưu ảnh"
			c.JSON(http.StatusInternalServerError, gin.H{
				"status": "failed",
				"error":  Err,
			})
			return
		}
	}

	err = configdb.DB.Where("ma_sp = ?", Pd.MaSP).Updates(&Pd).Error
	if err != nil {
		Err = "Không thể chỉnh sửa sản phẩm lúc này"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	configredis.RedisClient.Del(configredis.Ctx, "homepage:products")
	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Sửa sản phẩm thành công",
	})

}

func CreateProducts(c *gin.Context) {

	var Err string

	var Pd product_models.SanPhamPost
	var err error

	Pd.TenSP = c.PostForm("ten_sp")
	giabanstr := c.PostForm("gia_ban")
	Pd.GiaBan, err = strconv.ParseFloat(giabanstr, 64)
	if err != nil {
		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	danhmuc64, err := strconv.ParseInt(c.PostForm("danh_muc_id"), 10, 8)

	if err != nil {
		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Pd.DanhMucID = int(danhmuc64)

	Pd.TrangThai = c.PostForm("trang_thai")

	Pd.DonVi = c.PostForm("don_vi")

	Pd.MoTa = c.PostForm("mo_ta")
	var id struct {
		ID int `json:"id"`
	}

	err = configdb.DB.Table("sanpham").Select("Max(id) as id").Scan(&id).Error

	if err != nil {
		Err = "khong the lay ma don"
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	id.ID++

	Pd.MaSP = GenerateMaSP(id.ID)

	if Pd.MaSP == "" {

		Err = "Dữ liệu đầu vào lỗi!"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	err = configdb.DB.Create(&Pd).Error

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		Err = "Không thể lưu ảnh"

		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Err = admin_service.SaveImage(Pd.MaSP, file.Filename)

	if Err != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	savePath := "C:\\Users\\ngoqu\\Mini-Store_MS\\Backend\\config\\image\\" + file.Filename
	if err := c.SaveUploadedFile(file, savePath); err != nil {

		Err = "Không thể lưu ảnh"
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}
	configredis.RedisClient.Del(configredis.Ctx, "homepage:products")

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Thêm sản phẩm thành công",
	})

}

func AdminLogin(c *gin.Context) {

	var input auth_models.LoginForm
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ", "status": "failed"})
		return
	}

	Res, Err := admin_service.AdminLogin(input)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Đăng nhập thành công!",
		"user":    Res,
	})

}

func GetDailyRevenue(c *gin.Context) {
	var input struct {
		TuNgay  string `json:"from"`
		DenNgay string `json:"to"`
	}

	var Err string

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ", "status": "failed"})
		return
	}

	var data []admin_models.DailyRevenue

	data, Err = admin_service.GetDailyRevenue(input.TuNgay, input.DenNgay)
	if Err != "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": Err, "status": "failed"})
		return
	}

	var Summary struct {
		TongDoanhThu    float32 `json:"tong_doanh_thu"`
		TongHoaDon      int16   `json:"tong_hoa_don"`
		TrungBinhHoaDon float32 `json:"trung_binh_hoa_don"`
	}

	Summary.TongDoanhThu = 0
	Summary.TongHoaDon = 0

	for _, v := range data {
		Summary.TongDoanhThu += v.TongDoanhThu
		Summary.TongHoaDon += int16(v.TongSoDon)
	}

	if Summary.TongHoaDon == 0 {
		Summary.TrungBinhHoaDon = 0
	} else {
		Summary.TrungBinhHoaDon = Summary.TongDoanhThu / float32(Summary.TongHoaDon)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"data":    data,
		"summary": Summary,
	})
}

func GetMonthRevenue(c *gin.Context) {
	var input struct {
		Thang int16 `json:"month"`
		Nam   int16 `json:"year"`
	}

	var Err string

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ", "status": "failed"})
		return
	}

	var data []admin_models.DailyRevenue

	data, Err = admin_service.GetMonthRevenue(input.Thang, input.Nam)
	if Err != "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": Err, "status": "failed"})
		return
	}

	var Summary struct {
		TongDoanhThu    float32 `json:"tong_doanh_thu"`
		TongHoaDon      int16   `json:"tong_hoa_don"`
		TrungBinhHoaDon float32 `json:"trung_binh_hoa_don"`
	}

	Summary.TongDoanhThu = 0
	Summary.TongHoaDon = 0

	for _, v := range data {
		Summary.TongDoanhThu += v.TongDoanhThu
		Summary.TongHoaDon += int16(v.TongSoDon)
	}

	if Summary.TongHoaDon == 0 {
		Summary.TrungBinhHoaDon = 0
	} else {
		Summary.TrungBinhHoaDon = Summary.TongDoanhThu / float32(Summary.TongHoaDon)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"data":    data,
		"summary": Summary,
	})

}

func GetYearRevenue(c *gin.Context) {
	var input struct {
		Nam int16 `json:"year"`
	}

	var Err string

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ", "status": "failed"})
		return
	}

	var data []admin_models.DailyRevenue

	data, Err = admin_service.GetYearRevenue(input.Nam)
	if Err != "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": Err, "status": "failed"})
		return
	}

	var Summary struct {
		TongDoanhThu    float32 `json:"tong_doanh_thu"`
		TongHoaDon      int16   `json:"tong_hoa_don"`
		TrungBinhHoaDon float32 `json:"trung_binh_hoa_don"`
	}

	Summary.TongDoanhThu = 0
	Summary.TongHoaDon = 0

	for _, v := range data {
		Summary.TongDoanhThu += v.TongDoanhThu
		Summary.TongHoaDon += int16(v.TongSoDon)
	}

	if Summary.TongHoaDon == 0 {
		Summary.TrungBinhHoaDon = 0
	} else {
		Summary.TrungBinhHoaDon = Summary.TongDoanhThu / float32(Summary.TongHoaDon)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"data":    data,
		"summary": Summary,
	})
}

func GenerateMaSP(id int) string {
	// %03d nghĩa là số nguyên được pad thành 3 chữ số, thêm số 0 ở trước nếu cần
	return fmt.Sprintf("SP%03d", id)
}

func DeleteOrder(c *gin.Context) {
	var input struct {
		Madon string `json:"ma_don"`
	}

	var Err string
	var flag bool

	err := c.ShouldBindBodyWithJSON(&input)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu không hợp lệ", "status": "failed"})
		return
	}

	flag, Err = admin_service.DeleteOrder(input.Madon)

	if !flag {
		c.JSON(http.StatusInternalServerError, gin.H{"error": Err, "status": "failed"})
		return
	}

	c.JSON(200, gin.H{"message": Err, "status": "success"})

}

func ChangeOrderPayMethod(c *gin.Context) {

	var ChangeStatus struct {
		MaDon  string `json:"ma_don"`
		Method string `json:"phuong_thuc_thanh_toan"`
	}

	var Err string

	err := c.ShouldBind(&ChangeStatus)

	if err != nil {
		Err = "Dữ liệu đầu vào không hợp lệ"
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	Err = admin_service.UpdateOrderPayMethod(ChangeStatus.MaDon, ChangeStatus.Method)

	if Err != "" {
		c.JSON(http.StatusBadGateway, gin.H{
			"status": "failed",
			"error":  Err,
		})
		return
	}

	c.JSON(200, gin.H{
		"status":  "success",
		"message": "Thay đổi phương thức thanh toán thành công",
	})

}
