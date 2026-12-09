package opencv

import (
	image "image"
	color "image/color"
	unsafe "unsafe"
)

type native_Mat struct{}
type native_OpenCVResult struct{}
type native_Points2fVector struct{}
type native_PointsVector struct{}

const (
	MatChannels1 = 0

	MatChannels2 = 8

	MatChannels3 = 16

	MatChannels4 = 24
)

type MatType int

const (
	MatTypeCV8U MatType = 0

	MatTypeCV8S MatType = 1

	MatTypeCV16U MatType = 2

	MatTypeCV16S MatType = 3

	MatTypeCV16SC2 = MatTypeCV16S + MatChannels2

	MatTypeCV32S MatType = 4

	MatTypeCV32F MatType = 5

	MatTypeCV64F MatType = 6

	MatTypeCV16F MatType = 7

	MatTypeCV8UC1 = MatTypeCV8U + MatChannels1

	MatTypeCV8UC2 = MatTypeCV8U + MatChannels2

	MatTypeCV8UC3 = MatTypeCV8U + MatChannels3

	MatTypeCV8UC4 = MatTypeCV8U + MatChannels4

	MatTypeCV8SC1 = MatTypeCV8S + MatChannels1

	MatTypeCV8SC2 = MatTypeCV8S + MatChannels2

	MatTypeCV8SC3 = MatTypeCV8S + MatChannels3

	MatTypeCV8SC4 = MatTypeCV8S + MatChannels4

	MatTypeCV16UC1 = MatTypeCV16U + MatChannels1

	MatTypeCV16UC2 = MatTypeCV16U + MatChannels2

	MatTypeCV16UC3 = MatTypeCV16U + MatChannels3

	MatTypeCV16UC4 = MatTypeCV16U + MatChannels4

	MatTypeCV16SC1 = MatTypeCV16S + MatChannels1

	MatTypeCV16SC3 = MatTypeCV16S + MatChannels3

	MatTypeCV16SC4 = MatTypeCV16S + MatChannels4

	MatTypeCV32SC1 = MatTypeCV32S + MatChannels1

	MatTypeCV32SC2 = MatTypeCV32S + MatChannels2

	MatTypeCV32SC3 = MatTypeCV32S + MatChannels3

	MatTypeCV32SC4 = MatTypeCV32S + MatChannels4

	MatTypeCV32FC1 = MatTypeCV32F + MatChannels1

	MatTypeCV32FC2 = MatTypeCV32F + MatChannels2

	MatTypeCV32FC3 = MatTypeCV32F + MatChannels3

	MatTypeCV32FC4 = MatTypeCV32F + MatChannels4

	MatTypeCV64FC1 = MatTypeCV64F + MatChannels1

	MatTypeCV64FC2 = MatTypeCV64F + MatChannels2

	MatTypeCV64FC3 = MatTypeCV64F + MatChannels3

	MatTypeCV64FC4 = MatTypeCV64F + MatChannels4

	MatTypeCV16FC1 = MatTypeCV16F + MatChannels1

	MatTypeCV16FC2 = MatTypeCV16F + MatChannels2

	MatTypeCV16FC3 = MatTypeCV16F + MatChannels3

	MatTypeCV16FC4 = MatTypeCV16F + MatChannels4
)

type CompareType int

const (
	CompareEQ CompareType = 0

	CompareGT CompareType = 1

	CompareGE CompareType = 2

	CompareLT CompareType = 3

	CompareLE CompareType = 4

	CompareNE CompareType = 5
)

type Point2f struct {
	X float32
	Y float32
}

func NewPoint2f(x, y float32) (r0 Point2f) { return }

var ErrEmptyByteSlice error

type Mat struct {
}

func NewMat() (r0 Mat) { return }

func NewMatFromCMat(c_mat unsafe.Pointer) (r0 Mat) { return }

func NewMatWithSize(rows int, cols int, mt MatType) (r0 Mat) { return }

func NewMatWithSizes(sizes []int, mt MatType) (r0 Mat) { return }

func NewMatWithSizesWithScalar(sizes []int, mt MatType, s Scalar) (r0 Mat) { return }

func NewMatWithSizesFromBytes(sizes []int, mt MatType, data []byte) (r0 Mat, r1 error) { return }

func NewMatFromScalar(s Scalar, mt MatType) (r0 Mat) { return }

func NewMatWithSizeFromScalar(s Scalar, rows int, cols int, mt MatType) (r0 Mat) { return }

func NewMatFromBytes(rows int, cols int, mt MatType, data []byte) (r0 Mat, r1 error) { return }

func Eye(rows int, cols int, mt MatType) (r0 Mat) { return }

func Zeros(rows int, cols int, mt MatType) (r0 Mat) { return }

func Ones(rows int, cols int, mt MatType) (r0 Mat) { return }

func (m *Mat) FromPtr(rows int, cols int, mt MatType, prow int, pcol int) (r0 Mat, r1 error) { return }

func (m *Mat) Ptr() (r0 native_Mat) { return }

func (m *Mat) Empty() (r0 bool) { return }

func (m *Mat) Closed() (r0 bool) { return }

func (m *Mat) IsContinuous() (r0 bool) { return }

func (m *Mat) Inv() {}

func (m *Mat) Col(col int) (r0 Mat) { return }

func (m *Mat) Row(row int) (r0 Mat) { return }

func (m *Mat) Clone() (r0 Mat) { return }

func (m *Mat) CopyTo(dst *Mat) {}

func (m *Mat) CopyToWithMask(dst *Mat, mask Mat) {}

func (m *Mat) ConvertTo(dst *Mat, mt MatType) {}

func (m *Mat) ConvertToWithParams(dst *Mat, mt MatType, alpha, beta float32) {}

func (m *Mat) Total() (r0 int) { return }

func (m *Mat) Size() (r0 []int) { return }

func (m *Mat) ToBytes() (r0 []byte) { return }

func (m *Mat) DataPtrUint8() (r0 []uint8, r1 error) { return }

func (m *Mat) DataPtrInt8() (r0 []int8, r1 error) { return }

func (m *Mat) DataPtrUint16() (r0 []uint16, r1 error) { return }

func (m *Mat) DataPtrInt16() (r0 []int16, r1 error) { return }

func (m *Mat) DataPtrFloat32() (r0 []float32, r1 error) { return }

func (m *Mat) DataPtrFloat64() (r0 []float64, r1 error) { return }

func (m *Mat) Region(rio image.Rectangle) (r0 Mat) { return }

func (m *Mat) Reshape(cn int, rows int) (r0 Mat) { return }

func (m *Mat) ConvertFp16() (r0 Mat) { return }

func (m *Mat) Mean() (r0 Scalar) { return }

func (m *Mat) MeanWithMask(mask Mat) (r0 Scalar) { return }

func (m *Mat) Sqrt() (r0 Mat) { return }

func (m *Mat) Sum() (r0 Scalar) { return }

func (m *Mat) PatchNaNs() {}

func LUT(src, wbLUT Mat, dst *Mat) {}

func (m *Mat) Rows() (r0 int) { return }

func (m *Mat) Cols() (r0 int) { return }

func (m *Mat) Channels() (r0 int) { return }

func (m *Mat) Type() (r0 MatType) { return }

func (m *Mat) Step() (r0 int) { return }

func (m *Mat) ElemSize() (r0 int) { return }

func (m *Mat) GetUCharAt(row int, col int) (r0 uint8) { return }

func (m *Mat) GetUCharAt3(x, y, z int) (r0 uint8) { return }

func (m *Mat) GetSCharAt(row int, col int) (r0 int8) { return }

func (m *Mat) GetSCharAt3(x, y, z int) (r0 int8) { return }

func (m *Mat) GetShortAt(row int, col int) (r0 int16) { return }

func (m *Mat) GetShortAt3(x, y, z int) (r0 int16) { return }

func (m *Mat) GetIntAt(row int, col int) (r0 int32) { return }

func (m *Mat) GetIntAt3(x, y, z int) (r0 int32) { return }

func (m *Mat) GetFloatAt(row int, col int) (r0 float32) { return }

func (m *Mat) GetFloatAt3(x, y, z int) (r0 float32) { return }

func (m *Mat) GetDoubleAt(row int, col int) (r0 float64) { return }

func (m *Mat) GetDoubleAt3(x, y, z int) (r0 float64) { return }

func (m *Mat) SetTo(s Scalar) {}

func (m *Mat) SetUCharAt(row int, col int, val uint8) {}

func (m *Mat) SetUCharAt3(x, y, z int, val uint8) {}

func (m *Mat) SetSCharAt(row int, col int, val int8) {}

func (m *Mat) SetSCharAt3(x, y, z int, val int8) {}

func (m *Mat) SetShortAt(row int, col int, val int16) {}

func (m *Mat) SetShortAt3(x, y, z int, val int16) {}

func (m *Mat) SetIntAt(row int, col int, val int32) {}

func (m *Mat) SetIntAt3(x, y, z int, val int32) {}

func (m *Mat) SetFloatAt(row int, col int, val float32) {}

func (m *Mat) SetFloatAt3(x, y, z int, val float32) {}

func (m *Mat) SetDoubleAt(row int, col int, val float64) {}

func (m *Mat) SetDoubleAt3(x, y, z int, val float64) {}

func (m *Mat) AddUChar(val uint8) {}

func (m *Mat) SubtractUChar(val uint8) {}

func (m *Mat) MultiplyUChar(val uint8) {}

func (m *Mat) DivideUChar(val uint8) {}

func (m *Mat) AddFloat(val float32) {}

func (m *Mat) SubtractFloat(val float32) {}

func (m *Mat) MultiplyFloat(val float32) {}

func (m *Mat) DivideFloat(val float32) {}

func (m *Mat) MultiplyMatrix(x Mat) (r0 Mat) { return }

func (m *Mat) T() (r0 Mat) { return }

func AbsDiff(src1, src2 Mat, dst *Mat) {}

func Add(src1, src2 Mat, dst *Mat) {}

func AddWeighted(src1 Mat, alpha float64, src2 Mat, beta float64, gamma float64, dst *Mat) {}

func BitwiseAnd(src1 Mat, src2 Mat, dst *Mat) {}

func BitwiseAndWithMask(src1 Mat, src2 Mat, dst *Mat, mask Mat) {}

func BitwiseNot(src1 Mat, dst *Mat) {}

func BitwiseNotWithMask(src1 Mat, dst *Mat, mask Mat) {}

func BitwiseOr(src1 Mat, src2 Mat, dst *Mat) {}

func BitwiseOrWithMask(src1 Mat, src2 Mat, dst *Mat, mask Mat) {}

func BitwiseXor(src1 Mat, src2 Mat, dst *Mat) {}

func BitwiseXorWithMask(src1 Mat, src2 Mat, dst *Mat, mask Mat) {}

func BatchDistance(src1 Mat, src2 Mat, dist Mat, dtype MatType, nidx Mat, normType NormType, K int, mask Mat, update int, crosscheck bool) {
}

func BorderInterpolate(p int, len int, borderType CovarFlags) (r0 int) { return }

type CovarFlags int

const (
	CovarScrambled CovarFlags = 0

	CovarNormal CovarFlags = 1

	CovarUseAvg CovarFlags = 2

	CovarScale CovarFlags = 4

	CovarRows CovarFlags = 8

	CovarCols CovarFlags = 16
)

func CalcCovarMatrix(samples Mat, covar *Mat, mean *Mat, flags CovarFlags, ctype MatType) {}

func CartToPolar(x Mat, y Mat, magnitude *Mat, angle *Mat, angleInDegrees bool) {}

func CheckRange(src Mat) (r0 bool) { return }

func Compare(src1 Mat, src2 Mat, dst *Mat, ct CompareType) {}

func CountNonZero(src Mat) (r0 int) { return }

func CompleteSymm(m Mat, lowerToUpper bool) {}

func ConvertScaleAbs(src Mat, dst *Mat, alpha float64, beta float64) {}

func CopyMakeBorder(src Mat, dst *Mat, top int, bottom int, left int, right int, bt BorderType, value color.RGBA) {
}

type DftFlags int

const (
	DftForward DftFlags = 0

	DftInverse DftFlags = 1

	DftScale DftFlags = 2

	DftRows DftFlags = 4

	DftComplexOutput DftFlags = 16

	DftRealOutput DftFlags = 32

	DftComplexInput DftFlags = 64

	DctInverse = DftInverse

	DctRows = DftRows
)

func DCT(src Mat, dst *Mat, flags DftFlags) {}

func Determinant(src Mat) (r0 float64) { return }

func DFT(src Mat, dst *Mat, flags DftFlags) {}

func Divide(src1 Mat, src2 Mat, dst *Mat) {}

func Eigen(src Mat, eigenvalues *Mat, eigenvectors *Mat) (r0 bool) { return }

func EigenNonSymmetric(src Mat, eigenvalues *Mat, eigenvectors *Mat) {}

func PCABackProject(data Mat, mean Mat, eigenvectors Mat, result *Mat) {}

func PCACompute(src Mat, mean *Mat, eigenvectors *Mat, eigenvalues *Mat, maxComponents int) {}

func PCAProject(data Mat, mean Mat, eigenvectors Mat, result *Mat) {}

func PSNR(src1 Mat, src2 Mat) (r0 float64) { return }

func SVBackSubst(w Mat, u Mat, vt Mat, rhs Mat, dst *Mat) {}

func SVDecomp(src Mat, w *Mat, u *Mat, vt *Mat) {}

func Exp(src Mat, dst *Mat) {}

func ExtractChannel(src Mat, dst *Mat, coi int) {}

func FindNonZero(src Mat, idx *Mat) {}

func Flip(src Mat, dst *Mat, flipCode int) {}

func Gemm(src1, src2 Mat, alpha float64, src3 Mat, beta float64, dst *Mat, flags int) {}

func GetOptimalDFTSize(vecsize int) (r0 int) { return }

func Hconcat(src1, src2 Mat, dst *Mat) {}

func Vconcat(src1, src2 Mat, dst *Mat) {}

type RotateFlag int

const (
	Rotate90Clockwise RotateFlag = 0

	Rotate180Clockwise RotateFlag = 1

	Rotate90CounterClockwise RotateFlag = 2
)

func Rotate(src Mat, dst *Mat, code RotateFlag) {}

func IDCT(src Mat, dst *Mat, flags int) {}

func IDFT(src Mat, dst *Mat, flags, nonzeroRows int) {}

func InRange(src, lb, ub Mat, dst *Mat) {}

func InRangeWithScalar(src Mat, lb, ub Scalar, dst *Mat) {}

func InsertChannel(src Mat, dst *Mat, coi int) {}

func Invert(src Mat, dst *Mat, flags SolveDecompositionFlags) (r0 float64) { return }

type KMeansFlags int

const (
	KMeansRandomCenters KMeansFlags = 0

	KMeansPPCenters KMeansFlags = 1

	KMeansUseInitialLabels KMeansFlags = 2
)

func KMeans(data Mat, k int, bestLabels *Mat, criteria TermCriteria, attempts int, flags KMeansFlags, centers *Mat) (r0 float64) {
	return
}

func KMeansPoints(points PointVector, k int, bestLabels *Mat, criteria TermCriteria, attempts int, flags KMeansFlags, centers *Mat) (r0 float64) {
	return
}

func Log(src Mat, dst *Mat) {}

func Magnitude(x, y Mat, magnitude *Mat) {}

func Mahalanobis(v1, v2, icovar Mat) (r0 float64) { return }

func MulTransposed(src Mat, dest *Mat, ata bool) {}

func Max(src1, src2 Mat, dst *Mat) {}

func MeanStdDev(src Mat, dst *Mat, dstStdDev *Mat) {}

func Merge(mv []Mat, dst *Mat) {}

func Min(src1, src2 Mat, dst *Mat) {}

func MinMaxIdx(input Mat) (r0, r1 float32, r2, r3 int) { return }

func MinMaxLoc(input Mat) (r0, r1 float32, r2, r3 image.Point) { return }

func MinMaxLocWithMask(input, mask Mat) (r0, r1 float32, r2, r3 image.Point) { return }

func MixChannels(src []Mat, dst []Mat, fromTo []int) {}

func MulSpectrums(a Mat, b Mat, dst *Mat, flags DftFlags) {}

func Multiply(src1 Mat, src2 Mat, dst *Mat) {}

func MultiplyWithParams(src1 Mat, src2 Mat, dst *Mat, scale float64, dtype MatType) {}

type NormType int

const (
	NormInf NormType = 1

	NormL1 NormType = 2

	NormL2 NormType = 4

	NormL2Sqr NormType = 5

	NormHamming NormType = 6

	NormHamming2 NormType = 7

	NormTypeMask NormType = 7

	NormRelative NormType = 8

	NormMinMax NormType = 32
)

func Normalize(src Mat, dst *Mat, alpha float64, beta float64, typ NormType) {}

func Norm(src1 Mat, normType NormType) (r0 float64) { return }

func NormWithMats(src1 Mat, src2 Mat, normType NormType) (r0 float64) { return }

func PerspectiveTransform(src Mat, dst *Mat, tm Mat) {}

type TermCriteriaType int

const (
	Count TermCriteriaType = 1

	MaxIter TermCriteriaType = 1

	EPS TermCriteriaType = 2
)

type SolveDecompositionFlags int

const (
	SolveDecompositionLu SolveDecompositionFlags = 0

	SolveDecompositionSvd SolveDecompositionFlags = 1

	SolveDecompositionEing SolveDecompositionFlags = 2

	SolveDecompositionCholesky SolveDecompositionFlags = 3

	SolveDecompositionQr SolveDecompositionFlags = 4

	SolveDecompositionNormal SolveDecompositionFlags = 5
)

func Solve(src1 Mat, src2 Mat, dst *Mat, flags SolveDecompositionFlags) (r0 bool) { return }

func SolveCubic(coeffs Mat, roots *Mat) (r0 int) { return }

func SolvePoly(coeffs Mat, roots *Mat, maxIters int) (r0 float64) { return }

type ReduceTypes int

const (
	ReduceSum ReduceTypes = 0

	ReduceAvg ReduceTypes = 1

	ReduceMax ReduceTypes = 2

	ReduceMin ReduceTypes = 3
)

func Reduce(src Mat, dst *Mat, dim int, rType ReduceTypes, dType MatType) {}

func ReduceArgMax(src Mat, dst *Mat, axis int, lastIndex bool) {}

func ReduceArgMin(src Mat, dst *Mat, axis int, lastIndex bool) {}

func Repeat(src Mat, nY int, nX int, dst *Mat) {}

func ScaleAdd(src1 Mat, alpha float64, src2 Mat, dst *Mat) {}

func SetIdentity(src Mat, scalar float64) {}

type SortFlags int

const (
	SortEveryRow SortFlags = 0

	SortEveryColumn SortFlags = 1

	SortAscending SortFlags = 0

	SortDescending SortFlags = 16
)

func Sort(src Mat, dst *Mat, flags SortFlags) {}

func SortIdx(src Mat, dst *Mat, flags SortFlags) {}

func Split(src Mat) (r0 []Mat) { return }

func Subtract(src1 Mat, src2 Mat, dst *Mat) {}

func Trace(src Mat) (r0 Scalar) { return }

func Transform(src Mat, dst *Mat, tm Mat) {}

func Transpose(src Mat, dst *Mat) {}

func TransposeND(src Mat, order []int, dst *Mat) {}

func Pow(src Mat, power float64, dst *Mat) {}

func PolarToCart(magnitude Mat, degree Mat, x *Mat, y *Mat, angleInDegrees bool) {}

func Phase(x, y Mat, angle *Mat, angleInDegrees bool) {}

type TermCriteria struct {
}

func NewTermCriteria(typ TermCriteriaType, maxCount int, epsilon float64) (r0 TermCriteria) { return }

type Scalar struct {
	Val1 float64
	Val2 float64
	Val3 float64
	Val4 float64
}

func NewScalar(v1 float64, v2 float64, v3 float64, v4 float64) (r0 Scalar) { return }

type KeyPoint struct {
	X, Y                  float64
	Size, Angle, Response float64
	Octave, ClassID       int
}

type DMatch struct {
	QueryIdx int
	TrainIdx int
	ImgIdx   int
	Distance float64
}

type Vecb []uint8

func (m *Mat) GetVecbAt(row int, col int) (r0 Vecb) { return }

type Vecf []float32

func (m *Mat) GetVecfAt(row int, col int) (r0 Vecf) { return }

type Vecd []float64

func (m *Mat) GetVecdAt(row int, col int) (r0 Vecd) { return }

type Veci []int32

func (m *Mat) GetVeciAt(row int, col int) (r0 Veci) { return }

type PointVector struct {
}

func NewPointVector() (r0 PointVector) { return }

func NewPointVectorFromPoints(pts []image.Point) (r0 PointVector) { return }

func NewPointVectorFromMat(mat Mat) (r0 PointVector) { return }

func (pv PointVector) IsNil() (r0 bool) { return }

func (pv PointVector) Size() (r0 int) { return }

func (pv PointVector) At(idx int) (r0 image.Point) { return }

func (pv PointVector) Append(point image.Point) {}

func (pv PointVector) ToPoints() (r0 []image.Point) { return }

func (pv PointVector) Close() {}

type PointsVector struct {
}

func NewPointsVector() (r0 PointsVector) { return }

func NewPointsVectorFromPoints(pts [][]image.Point) (r0 PointsVector) { return }

func (pvs PointsVector) P() (r0 native_PointsVector) { return }

func (pvs PointsVector) ToPoints() (r0 [][]image.Point) { return }

func (pvs PointsVector) IsNil() (r0 bool) { return }

func (pvs PointsVector) Size() (r0 int) { return }

func (pvs PointsVector) At(idx int) (r0 PointVector) { return }

func (pvs PointsVector) Append(pv PointVector) {}

func (pvs PointsVector) Close() {}

type Point2fVector struct {
}

func NewPoint2fVector() (r0 Point2fVector) { return }

func NewPoint2fVectorFromPoints(pts []Point2f) (r0 Point2fVector) { return }

func NewPoint2fVectorFromMat(mat Mat) (r0 Point2fVector) { return }

func (pfv Point2fVector) IsNil() (r0 bool) { return }

func (pfv Point2fVector) Size() (r0 int) { return }

func (pfv Point2fVector) At(idx int) (r0 Point2f) { return }

func (pfv Point2fVector) ToPoints() (r0 []Point2f) { return }

func (pfv Point2fVector) Close() {}

func GetTickCount() (r0 float64) { return }

func GetTickFrequency() (r0 float64) { return }

func (m *Mat) RowRange(start, end int) (r0 Mat) { return }

func (m *Mat) ColRange(start, end int) (r0 Mat) { return }

type RNG struct {
}

type RNGDistType int

const (
	RNGDistUniform RNGDistType = 0

	RNGDistNormal RNGDistType = 1
)

func TheRNG() (r0 RNG) { return }

func SetRNGSeed(seed int) {}

func (r *RNG) Fill(mat *Mat, distType RNGDistType, a, b float64, saturateRange bool) {}

func (r *RNG) Gaussian(sigma float64) (r0 float64) { return }

func (r *RNG) Next() (r0 uint) { return }

func RandN(mat *Mat, mean, stddev Scalar) {}

func RandShuffle(mat *Mat) {}

func RandShuffleWithParams(mat *Mat, iterFactor float64, rng RNG) {}

func RandU(mat *Mat, low, high Scalar) {}

type NativeByteBuffer struct {
}

func (buffer *NativeByteBuffer) GetBytes() (r0 []byte) { return }

func (buffer *NativeByteBuffer) Len() (r0 int) { return }

func (buffer *NativeByteBuffer) Close() {}

type Points2fVector struct {
}

func NewPoints2fVector() (r0 Points2fVector) { return }

func NewPoints2fVectorFromPoints(pts [][]Point2f) (r0 Points2fVector) { return }

func (pvs Points2fVector) P() (r0 native_Points2fVector) { return }

func (pvs Points2fVector) ToPoints() (r0 [][]Point2f) { return }

func (pvs Points2fVector) IsNil() (r0 bool) { return }

func (pvs Points2fVector) Size() (r0 int) { return }

func (pvs Points2fVector) At(idx int) (r0 Point2fVector) { return }

func (pvs Points2fVector) Append(pv Point2fVector) {}

func (pvs Points2fVector) Close() {}

type Point3f struct {
	X float32
	Y float32
	Z float32
}

func NewPoint3f(x, y, z float32) (r0 Point3f) { return }

type Point3fVector struct {
}

func NewPoint3fVector() (r0 Point3fVector) { return }

func NewPoint3fVectorFromPoints(pts []Point3f) (r0 Point3fVector) { return }

func NewPoint3fVectorFromMat(mat Mat) (r0 Point3fVector) { return }

func (pfv Point3fVector) IsNil() (r0 bool) { return }

func (pfv Point3fVector) Size() (r0 int) { return }

func (pfv Point3fVector) At(idx int) (r0 Point3f) { return }

func (pfv Point3fVector) Append(point Point3f) {}

func (pfv Point3fVector) ToPoints() (r0 []Point3f) { return }

func (pfv Point3fVector) Close() {}

type Points3fVector struct {
}

func NewPoints3fVector() (r0 Points3fVector) { return }

func NewPoints3fVectorFromPoints(pts [][]Point3f) (r0 Points3fVector) { return }

func (pvs Points3fVector) ToPoints() (r0 [][]Point3f) { return }

func (pvs Points3fVector) IsNil() (r0 bool) { return }

func (pvs Points3fVector) Size() (r0 int) { return }

func (pvs Points3fVector) At(idx int) (r0 Point3fVector) { return }

func (pvs Points3fVector) Append(pv Point3fVector) {}

func (pvs Points3fVector) Close() {}

func SetNumThreads(n int) {}

func GetNumThreads() (r0 int) { return }

func NewRotatedRect(center image.Point, width int, height int, angle float64) (r0 RotatedRect) {
	return
}

func NewRotatedRect2f(center Point2f, width float32, height float32, angle float64) (r0 RotatedRect2f) {
	return
}

func LastExceptionError() (r0 error) { return }

func GetLastExceptionMessage() (r0 string) { return }

func ClearLastException() {}

func GetLastException() (r0 int) { return }

func OpenCVResult(result native_OpenCVResult) (r0 error) { return }

func (c MatType) String() (r0 string) { return }

func (c CompareType) String() (r0 string) { return }

func (c CovarFlags) String() (r0 string) { return }

func (c DftFlags) String() (r0 string) { return }

func (c RotateFlag) String() (r0 string) { return }

func (c KMeansFlags) String() (r0 string) { return }

func (c NormType) String() (r0 string) { return }

func (c TermCriteriaType) String() (r0 string) { return }

func (c SolveDecompositionFlags) String() (r0 string) { return }

func (c ReduceTypes) String() (r0 string) { return }

func (c SortFlags) String() (r0 string) { return }

type IMReadFlag int

const (
	IMReadUnchanged IMReadFlag = -1

	IMReadGrayScale IMReadFlag = 0

	IMReadColor IMReadFlag = 1

	IMReadAnyDepth IMReadFlag = 2

	IMReadAnyColor IMReadFlag = 4

	IMReadLoadGDAL IMReadFlag = 8

	IMReadReducedGrayscale2 IMReadFlag = 16

	IMReadReducedColor2 IMReadFlag = 17

	IMReadReducedGrayscale4 IMReadFlag = 32

	IMReadReducedColor4 IMReadFlag = 33

	IMReadReducedGrayscale8 IMReadFlag = 64

	IMReadReducedColor8 IMReadFlag = 65

	IMReadIgnoreOrientation IMReadFlag = 128
)

const (
	IMWriteJpegQuality = 1

	IMWriteJpegProgressive = 2

	IMWriteJpegOptimize = 3

	IMWriteJpegRstInterval = 4

	IMWriteJpegLumaQuality = 5

	IMWriteJpegChromaQuality = 6

	IMWritePngCompression = 16

	IMWritePngStrategy = 17

	IMWritePngBilevel = 18

	IMWritePxmBinary = 32

	IMWriteWebpQuality = 64

	IMWritePamTupletype = 128

	IMWritePngStrategyDefault = 0

	IMWritePngStrategyFiltered = 1

	IMWritePngStrategyHuffmanOnly = 2

	IMWritePngStrategyRle = 3

	IMWritePngStrategyFixed = 4
)

func IMRead(name string, flags IMReadFlag) (r0 Mat) { return }

func IMReadMulti(name string, flags IMReadFlag) (r0 []Mat) { return }

func IMReadMulti_WithParams(name string, start int, count int, flags IMReadFlag) (r0 []Mat) { return }

func IMWrite(name string, img Mat) (r0 bool) { return }

func IMWriteWithParams(name string, img Mat, params []int) (r0 bool) { return }

type FileExt string

const (
	PNGFileExt FileExt = ".png"

	JPEGFileExt FileExt = ".jpg"

	GIFFileExt FileExt = ".gif"
)

func IMEncode(fileExt FileExt, img Mat) (r0 *NativeByteBuffer, r1 error) { return }

func IMEncodeWithParams(fileExt FileExt, img Mat, params []int) (r0 *NativeByteBuffer, r1 error) {
	return
}

func IMDecode(buf []byte, flags IMReadFlag) (r0 Mat, r1 error) { return }

func IMDecodeIntoMat(buf []byte, flags IMReadFlag, dest *Mat) (r0 error) { return }

func ArcLength(curve PointVector, isClosed bool) (r0 float64) { return }

func ApproxPolyDP(curve PointVector, epsilon float64, closed bool) (r0 PointVector) { return }

func ConvexHull(points PointVector, hull *Mat, clockwise bool, returnPoints bool) {}

func ConvexityDefects(contour PointVector, hull Mat, result *Mat) {}

func CvtColor(src Mat, dst *Mat, code ColorConversionCode) {}

func Demosaicing(src Mat, dst *Mat, code ColorConversionCode) {}

func EqualizeHist(src Mat, dst *Mat) {}

func CalcHist(src []Mat, channels []int, mask Mat, hist *Mat, size []int, ranges []float64, acc bool) {
}

func CalcBackProject(src []Mat, channels []int, hist Mat, backProject *Mat, ranges []float64, uniform bool) {
}

type HistCompMethod int

const (
	HistCmpCorrel HistCompMethod = 0

	HistCmpChiSqr HistCompMethod = 1

	HistCmpIntersect HistCompMethod = 2

	HistCmpBhattacharya HistCompMethod = 3

	HistCmpHellinger = HistCmpBhattacharya

	HistCmpChiSqrAlt HistCompMethod = 4

	HistCmpKlDiv HistCompMethod = 5
)

func CompareHist(hist1 Mat, hist2 Mat, method HistCompMethod) (r0 float32) { return }

func EMD(signature1, signature2 Mat, typ DistanceTypes) (r0 float32) { return }

func ClipLine(imgSize image.Point, pt1 image.Point, pt2 image.Point) (r0 bool) { return }

func BilateralFilter(src Mat, dst *Mat, diameter int, sigmaColor float64, sigmaSpace float64) {}

func Blur(src Mat, dst *Mat, ksize image.Point) {}

func BoxFilter(src Mat, dst *Mat, depth int, ksize image.Point) {}

func SqBoxFilter(src Mat, dst *Mat, depth int, ksize image.Point) {}

func Dilate(src Mat, dst *Mat, kernel Mat) {}

func DilateWithParams(src Mat, dst *Mat, kernel Mat, anchor image.Point, iterations, borderType BorderType, borderValue color.RGBA) {
}

type DistanceTransformLabelTypes int

const (
	DistanceLabelCComp DistanceTransformLabelTypes = 0

	DistanceLabelPixel
)

type DistanceTransformMasks int

const (
	DistanceMask3 DistanceTransformMasks = 0

	DistanceMask5

	DistanceMaskPrecise
)

func DistanceTransform(src Mat, dst *Mat, labels *Mat, distType DistanceTypes, maskSize DistanceTransformMasks, labelType DistanceTransformLabelTypes) {
}

func Erode(src Mat, dst *Mat, kernel Mat) {}

func ErodeWithParams(src Mat, dst *Mat, kernel Mat, anchor image.Point, iterations, borderType int) {}

func ErodeWithParamsAndBorderValue(src Mat, dst *Mat, kernel Mat, anchor image.Point, iterations, borderType int, borderValue Scalar) {
}

type RetrievalMode int

const (
	RetrievalExternal RetrievalMode = 0

	RetrievalList RetrievalMode = 1

	RetrievalCComp RetrievalMode = 2

	RetrievalTree RetrievalMode = 3

	RetrievalFloodfill RetrievalMode = 4
)

type ContourApproximationMode int

const (
	ChainApproxNone ContourApproximationMode = 1

	ChainApproxSimple ContourApproximationMode = 2

	ChainApproxTC89L1 ContourApproximationMode = 3

	ChainApproxTC89KCOS ContourApproximationMode = 4
)

func BoundingRect(contour PointVector) (r0 image.Rectangle) { return }

func BoxPoints(rect RotatedRect, pts *Mat) {}

func BoxPoints2f(rect RotatedRect2f, pts *Mat) {}

func ContourArea(contour PointVector) (r0 float64) { return }

type RotatedRect struct {
	Points       []image.Point
	BoundingRect image.Rectangle
	Center       image.Point
	Width        int
	Height       int
	Angle        float64
}

type RotatedRect2f struct {
	Points       []Point2f
	BoundingRect image.Rectangle
	Center       Point2f
	Width        float32
	Height       float32
	Angle        float64
}

func MinAreaRect(points PointVector) (r0 RotatedRect) { return }

func MinAreaRect2f(points PointVector) (r0 RotatedRect2f) { return }

func FitEllipse(pts PointVector) (r0 RotatedRect) { return }

func MinEnclosingCircle(pts PointVector) (r0, r1, r2 float32) { return }

func FindContours(src Mat, mode RetrievalMode, method ContourApproximationMode) (r0 PointsVector) {
	return
}

func FindContoursWithParams(src Mat, hierarchy *Mat, mode RetrievalMode, method ContourApproximationMode) (r0 PointsVector) {
	return
}

func PointPolygonTest(pts PointVector, pt image.Point, measureDist bool) (r0 float64) { return }

type ConnectedComponentsAlgorithmType int

const (
	CCL_WU ConnectedComponentsAlgorithmType = 0

	CCL_DEFAULT ConnectedComponentsAlgorithmType = 1

	CCL_GRANA ConnectedComponentsAlgorithmType = 2
)

func ConnectedComponents(src Mat, labels *Mat) (r0 int) { return }

func ConnectedComponentsWithParams(src Mat, labels *Mat, conn int, ltype MatType,
	ccltype ConnectedComponentsAlgorithmType) (r0 int) {
	return
}

type ConnectedComponentsTypes int

const (
	CC_STAT_LEFT ConnectedComponentsTypes = 0

	CC_STAT_TOP ConnectedComponentsTypes = 1

	CC_STAT_WIDTH ConnectedComponentsTypes = 2

	CC_STAT_HEIGHT ConnectedComponentsTypes = 3

	CC_STAT_AREA ConnectedComponentsTypes = 4

	CC_STAT_MAX ConnectedComponentsTypes = 5
)

func ConnectedComponentsWithStats(src Mat, labels *Mat, stats *Mat, centroids *Mat) (r0 int) { return }

func ConnectedComponentsWithStatsWithParams(src Mat, labels *Mat, stats *Mat, centroids *Mat,
	conn int, ltype MatType, ccltype ConnectedComponentsAlgorithmType) (r0 int) {
	return
}

type TemplateMatchMode int

const (
	TmSqdiff TemplateMatchMode = 0

	TmSqdiffNormed TemplateMatchMode = 1

	TmCcorr TemplateMatchMode = 2

	TmCcorrNormed TemplateMatchMode = 3

	TmCcoeff TemplateMatchMode = 4

	TmCcoeffNormed TemplateMatchMode = 5
)

func MatchTemplate(image Mat, templ Mat, result *Mat, method TemplateMatchMode, mask Mat) {}

func Moments(src Mat, binaryImage bool) (r0 map[string]float64) { return }

func PyrDown(src Mat, dst *Mat, ksize image.Point, borderType BorderType) {}

func PyrUp(src Mat, dst *Mat, ksize image.Point, borderType BorderType) {}

func MorphologyDefaultBorderValue() (r0 Scalar) { return }

func MorphologyEx(src Mat, dst *Mat, op MorphType, kernel Mat) {}

func MorphologyExWithParams(src Mat, dst *Mat, op MorphType, kernel Mat, iterations int, borderType BorderType) {
}

type MorphShape int

const (
	MorphRect MorphShape = 0

	MorphCross MorphShape = 1

	MorphEllipse MorphShape = 2
)

func GetStructuringElement(shape MorphShape, ksize image.Point) (r0 Mat) { return }

type MorphType int

const (
	MorphErode MorphType = 0

	MorphDilate MorphType = 1

	MorphOpen MorphType = 2

	MorphClose MorphType = 3

	MorphGradient MorphType = 4

	MorphTophat MorphType = 5

	MorphBlackhat MorphType = 6

	MorphHitmiss MorphType = 7
)

type BorderType int

const (
	BorderConstant BorderType = 0

	BorderReplicate BorderType = 1

	BorderReflect BorderType = 2

	BorderWrap BorderType = 3

	BorderReflect101 BorderType = 4

	BorderTransparent BorderType = 5

	BorderDefault = BorderReflect101

	BorderIsolated BorderType = 16
)

func GaussianBlur(src Mat, dst *Mat, ksize image.Point, sigmaX float64,
	sigmaY float64, borderType BorderType) {
}

func GetGaussianKernel(ksize int, sigma float64) (r0 Mat) { return }

func GetGaussianKernelWithParams(ksize int, sigma float64, ktype MatType) (r0 Mat) { return }

func Sobel(src Mat, dst *Mat, ddepth MatType, dx, dy, ksize int, scale, delta float64, borderType BorderType) {
}

func SpatialGradient(src Mat, dx, dy *Mat, ksize MatType, borderType BorderType) {}

func Laplacian(src Mat, dst *Mat, dDepth MatType, size int, scale float64,
	delta float64, borderType BorderType) {
}

func Scharr(src Mat, dst *Mat, dDepth MatType, dx int, dy int, scale float64,
	delta float64, borderType BorderType) {
}

func MedianBlur(src Mat, dst *Mat, ksize int) {}

func Canny(src Mat, edges *Mat, t1 float32, t2 float32) {}

func CornerSubPix(img Mat, corners *Mat, winSize image.Point, zeroZone image.Point, criteria TermCriteria) {
}

func GoodFeaturesToTrack(img Mat, corners *Mat, maxCorners int, quality float64, minDist float64) {}

type GrabCutMode int

const (
	GCInitWithRect GrabCutMode = 0

	GCInitWithMask GrabCutMode = 1

	GCEval GrabCutMode = 2

	GCEvalFreezeModel GrabCutMode = 3
)

func GrabCut(img Mat, mask *Mat, r image.Rectangle, bgdModel *Mat, fgdModel *Mat, iterCount int, mode GrabCutMode) {
}

type HoughMode int

const (
	HoughStandard HoughMode = 0

	HoughProbabilistic HoughMode = 1

	HoughMultiScale HoughMode = 2

	HoughGradient HoughMode = 3
)

func HoughCircles(src Mat, circles *Mat, method HoughMode, dp, minDist float64) {}

func HoughCirclesWithParams(src Mat, circles *Mat, method HoughMode, dp, minDist, param1, param2 float64, minRadius, maxRadius int) {
}

func HoughLines(src Mat, lines *Mat, rho float32, theta float32, threshold int) {}

func HoughLinesP(src Mat, lines *Mat, rho float32, theta float32, threshold int) {}

func HoughLinesPWithParams(src Mat, lines *Mat, rho float32, theta float32, threshold int, minLineLength float32, maxLineGap float32) {
}

func HoughLinesPointSet(points Mat, lines *Mat, linesMax int, threshold int,
	minRho float32, maxRho float32, rhoStep float32,
	minTheta float32, maxTheta float32, thetaStep float32) {
}

func Integral(src Mat, sum *Mat, sqsum *Mat, tilted *Mat) {}

type ThresholdType int

const (
	ThresholdBinary ThresholdType = 0

	ThresholdBinaryInv ThresholdType = 1

	ThresholdTrunc ThresholdType = 2

	ThresholdToZero ThresholdType = 3

	ThresholdToZeroInv ThresholdType = 4

	ThresholdMask ThresholdType = 7

	ThresholdOtsu ThresholdType = 8

	ThresholdTriangle ThresholdType = 16
)

func Threshold(src Mat, dst *Mat, thresh float32, maxvalue float32, typ ThresholdType) (r0 float32) {
	return
}

type AdaptiveThresholdType int

const (
	AdaptiveThresholdMean AdaptiveThresholdType = 0

	AdaptiveThresholdGaussian AdaptiveThresholdType = 1
)

func AdaptiveThreshold(src Mat, dst *Mat, maxValue float32, adaptiveTyp AdaptiveThresholdType, typ ThresholdType, blockSize int, c float32) {
}

func ArrowedLine(img *Mat, pt1 image.Point, pt2 image.Point, c color.RGBA, thickness int) {}

func Circle(img *Mat, center image.Point, radius int, c color.RGBA, thickness int) {}

func CircleWithParams(img *Mat, center image.Point, radius int, c color.RGBA, thickness int, lineType LineType, shift int) {
}

func Ellipse(img *Mat, center, axes image.Point, angle, startAngle, endAngle float64, c color.RGBA, thickness int) {
}

func EllipseWithParams(img *Mat, center, axes image.Point, angle, startAngle, endAngle float64, c color.RGBA, thickness int, lineType LineType, shift int) {
}

func Line(img *Mat, pt1 image.Point, pt2 image.Point, c color.RGBA, thickness int) {}

func Rectangle(img *Mat, r image.Rectangle, c color.RGBA, thickness int) {}

func RectangleWithParams(img *Mat, r image.Rectangle, c color.RGBA, thickness int, lineType LineType, shift int) {
}

func FillPoly(img *Mat, pts PointsVector, c color.RGBA) {}

func FillPolyWithParams(img *Mat, pts PointsVector, c color.RGBA, lineType LineType, shift int, offset image.Point) {
}

func Polylines(img *Mat, pts PointsVector, isClosed bool, c color.RGBA, thickness int) {}

type HersheyFont int

const (
	FontHersheySimplex HersheyFont = 0

	FontHersheyPlain HersheyFont = 1

	FontHersheyDuplex HersheyFont = 2

	FontHersheyComplex HersheyFont = 3

	FontHersheyTriplex HersheyFont = 4

	FontHersheyComplexSmall HersheyFont = 5

	FontHersheyScriptSimplex HersheyFont = 6

	FontHersheyScriptComplex HersheyFont = 7

	FontItalic HersheyFont = 16
)

type LineType int

const (
	Filled LineType = -1

	Line4 LineType = 4

	Line8 LineType = 8

	LineAA LineType = 16
)

func GetTextSize(text string, fontFace HersheyFont, fontScale float64, thickness int) (r0 image.Point) {
	return
}

func GetTextSizeWithBaseline(text string, fontFace HersheyFont, fontScale float64, thickness int) (r0 image.Point, r1 int) {
	return
}

func PutText(img *Mat, text string, org image.Point, fontFace HersheyFont, fontScale float64, c color.RGBA, thickness int) {
}

func PutTextWithParams(img *Mat, text string, org image.Point, fontFace HersheyFont, fontScale float64, c color.RGBA, thickness int, lineType LineType, bottomLeftOrigin bool) {
}

type InterpolationFlags int

const (
	InterpolationNearestNeighbor InterpolationFlags = 0

	InterpolationLinear InterpolationFlags = 1

	InterpolationCubic InterpolationFlags = 2

	InterpolationArea InterpolationFlags = 3

	InterpolationLanczos4 InterpolationFlags = 4

	InterpolationDefault = InterpolationLinear

	InterpolationMax InterpolationFlags = 7

	WarpFillOutliers = 8

	WarpInverseMap = 16
)

func Resize(src Mat, dst *Mat, sz image.Point, fx, fy float64, interp InterpolationFlags) {}

func GetRectSubPix(src Mat, patchSize image.Point, center image.Point, dst *Mat) {}

func GetRotationMatrix2D(center image.Point, angle, scale float64) (r0 Mat) { return }

func WarpAffine(src Mat, dst *Mat, m Mat, sz image.Point) {}

func WarpAffineWithParams(src Mat, dst *Mat, m Mat, sz image.Point, flags InterpolationFlags, borderType BorderType, borderValue color.RGBA) {
}

func WarpPerspective(src Mat, dst *Mat, m Mat, sz image.Point) {}

func WarpPerspectiveWithParams(src Mat, dst *Mat, m Mat, sz image.Point, flags InterpolationFlags, borderType BorderType, borderValue color.RGBA) {
}

func Watershed(image Mat, markers *Mat) {}

type ColormapTypes int

const (
	ColormapAutumn  ColormapTypes = 0
	ColormapBone    ColormapTypes = 1
	ColormapJet     ColormapTypes = 2
	ColormapWinter  ColormapTypes = 3
	ColormapRainbow ColormapTypes = 4
	ColormapOcean   ColormapTypes = 5
	ColormapSummer  ColormapTypes = 6
	ColormapSpring  ColormapTypes = 7
	ColormapCool    ColormapTypes = 8
	ColormapHsv     ColormapTypes = 9
	ColormapPink    ColormapTypes = 10
	ColormapHot     ColormapTypes = 11
	ColormapParula  ColormapTypes = 12
)

func ApplyColorMap(src Mat, dst *Mat, colormapType ColormapTypes) {}

func ApplyCustomColorMap(src Mat, dst *Mat, customColormap Mat) {}

func GetPerspectiveTransform(src, dst PointVector) (r0 Mat) { return }

func GetPerspectiveTransform2f(src, dst Point2fVector) (r0 Mat) { return }

func GetAffineTransform(src, dst PointVector) (r0 Mat) { return }

func GetAffineTransform2f(src, dst Point2fVector) (r0 Mat) { return }

type HomographyMethod int

const (
	HomographyMethodAllPoints HomographyMethod = 0
	HomographyMethodLMEDS     HomographyMethod = 4
	HomographyMethodRANSAC    HomographyMethod = 8
	HomographyMethodRHO       HomographyMethod = 16
)

func DrawContours(img *Mat, contours PointsVector, contourIdx int, c color.RGBA, thickness int) {}

func DrawContoursWithParams(img *Mat, contours PointsVector, contourIdx int, c color.RGBA, thickness int, lineType LineType, hierarchy Mat, maxLevel int, offset image.Point) {
}

func Remap(src Mat, dst, map1, map2 *Mat, interpolation InterpolationFlags, borderMode BorderType, borderValue color.RGBA) {
}

func Filter2D(src Mat, dst *Mat, ddepth MatType, kernel Mat, anchor image.Point, delta float64, borderType BorderType) {
}

func SepFilter2D(src Mat, dst *Mat, ddepth MatType, kernelX, kernelY Mat, anchor image.Point, delta float64, borderType BorderType) {
}

func LogPolar(src Mat, dst *Mat, center image.Point, m float64, flags InterpolationFlags) {}

func LinearPolar(src Mat, dst *Mat, center image.Point, maxRadius float64, flags InterpolationFlags) {
}

type DistanceTypes int

const (
	DistUser   DistanceTypes = 0
	DistL1     DistanceTypes = 1
	DistL2     DistanceTypes = 2
	DistC      DistanceTypes = 3
	DistL12    DistanceTypes = 4
	DistFair   DistanceTypes = 5
	DistWelsch DistanceTypes = 6
	DistHuber  DistanceTypes = 7
)

func FitLine(pts PointVector, line *Mat, distType DistanceTypes, param, reps, aeps float64) {}

type ShapeMatchModes int

const (
	ContoursMatchI1 ShapeMatchModes = 1
	ContoursMatchI2 ShapeMatchModes = 2
	ContoursMatchI3 ShapeMatchModes = 3
)

func MatchShapes(contour1 PointVector, contour2 PointVector, method ShapeMatchModes, parameter float64) (r0 float64) {
	return
}

type CLAHE struct {
}

func NewCLAHE() (r0 CLAHE) { return }

func NewCLAHEWithParams(clipLimit float64, tileGridSize image.Point) (r0 CLAHE) { return }

func (c *CLAHE) Close() (r0 error) { return }

func (c *CLAHE) Apply(src Mat, dst *Mat) {}

func InvertAffineTransform(src Mat, dst *Mat) {}

func PhaseCorrelate(src1, src2, window Mat) (r0 Point2f, r1 float64) { return }

func CreateHanningWindow(img *Mat, size image.Point, typ MatType) {}

func (m *Mat) ToImage() (r0 image.Image, r1 error) { return }

func (m *Mat) ToImageYUV() (r0 *image.YCbCr, r1 error) { return }

func (m *Mat) ToImageYUVWithParams(ratio image.YCbCrSubsampleRatio) (r0 *image.YCbCr, r1 error) {
	return
}

func ImageToMatRGBA(img image.Image) (r0 Mat, r1 error) { return }

func ImageToMatRGB(img image.Image) (r0 Mat, r1 error) { return }

func ImageGrayToMatGray(img *image.Gray) (r0 Mat, r1 error) { return }

func Accumulate(src Mat, dst *Mat) {}

func AccumulateWithMask(src Mat, dst *Mat, mask Mat) {}

func AccumulateSquare(src Mat, dst *Mat) {}

func AccumulateSquareWithMask(src Mat, dst *Mat, mask Mat) {}

func AccumulateProduct(src1 Mat, src2 Mat, dst *Mat) {}

func AccumulateProductWithMask(src1 Mat, src2 Mat, dst *Mat, mask Mat) {}

func AccumulatedWeighted(src Mat, dst *Mat, alpha float64) {}

func AccumulatedWeightedWithMask(src Mat, dst *Mat, alpha float64, mask Mat) {}

type ColorConversionCode int

const (
	ColorBGRToBGRA ColorConversionCode = 0

	ColorRGBToRGBA ColorConversionCode = ColorBGRToBGRA

	ColorBGRAToBGR ColorConversionCode = 1

	ColorRGBAToRGB ColorConversionCode = ColorBGRAToBGR

	ColorBGRToRGBA ColorConversionCode = 2

	ColorRGBToBGRA ColorConversionCode = ColorBGRToRGBA

	ColorRGBAToBGR ColorConversionCode = 3

	ColorBGRAToRGB ColorConversionCode = ColorRGBAToBGR

	ColorBGRToRGB ColorConversionCode = 4

	ColorRGBToBGR ColorConversionCode = ColorBGRToRGB

	ColorBGRAToRGBA ColorConversionCode = 5

	ColorRGBAToBGRA ColorConversionCode = ColorBGRAToRGBA

	ColorBGRToGray ColorConversionCode = 6

	ColorRGBToGray ColorConversionCode = 7

	ColorGrayToBGR ColorConversionCode = 8

	ColorGrayToRGB ColorConversionCode = ColorGrayToBGR

	ColorGrayToBGRA ColorConversionCode = 9

	ColorGrayToRGBA ColorConversionCode = ColorGrayToBGRA

	ColorBGRAToGray ColorConversionCode = 10

	ColorRGBAToGray ColorConversionCode = 11

	ColorBGRToBGR565 ColorConversionCode = 12

	ColorRGBToBGR565 ColorConversionCode = 13

	ColorBGR565ToBGR ColorConversionCode = 14

	ColorBGR565ToRGB ColorConversionCode = 15

	ColorBGRAToBGR565 ColorConversionCode = 16

	ColorRGBAToBGR565 ColorConversionCode = 17

	ColorBGR565ToBGRA ColorConversionCode = 18

	ColorBGR565ToRGBA ColorConversionCode = 19

	ColorGrayToBGR565 ColorConversionCode = 20

	ColorBGR565ToGray ColorConversionCode = 21

	ColorBGRToBGR555 ColorConversionCode = 22

	ColorRGBToBGR555 ColorConversionCode = 23

	ColorBGR555ToBGR ColorConversionCode = 24

	ColorBGR555ToRGB ColorConversionCode = 25

	ColorBGRAToBGR555 ColorConversionCode = 26

	ColorRGBAToBGR555 ColorConversionCode = 27

	ColorBGR555ToBGRA ColorConversionCode = 28

	ColorBGR555ToRGBA ColorConversionCode = 29

	ColorGrayToBGR555 ColorConversionCode = 30

	ColorBGR555ToGRAY ColorConversionCode = 31

	ColorBGRToXYZ ColorConversionCode = 32

	ColorRGBToXYZ ColorConversionCode = 33

	ColorXYZToBGR ColorConversionCode = 34

	ColorXYZToRGB ColorConversionCode = 35

	ColorBGRToYCrCb ColorConversionCode = 36

	ColorRGBToYCrCb ColorConversionCode = 37

	ColorYCrCbToBGR ColorConversionCode = 38

	ColorYCrCbToRGB ColorConversionCode = 39

	ColorBGRToHSV ColorConversionCode = 40

	ColorRGBToHSV ColorConversionCode = 41

	ColorBGRToLab ColorConversionCode = 44

	ColorRGBToLab ColorConversionCode = 45

	ColorBGRToLuv ColorConversionCode = 50

	ColorRGBToLuv ColorConversionCode = 51

	ColorBGRToHLS ColorConversionCode = 52

	ColorRGBToHLS ColorConversionCode = 53

	ColorHSVToBGR ColorConversionCode = 54

	ColorHSVToRGB ColorConversionCode = 55

	ColorLabToBGR ColorConversionCode = 56

	ColorLabToRGB ColorConversionCode = 57

	ColorLuvToBGR ColorConversionCode = 58

	ColorLuvToRGB ColorConversionCode = 59

	ColorHLSToBGR ColorConversionCode = 60

	ColorHLSToRGB ColorConversionCode = 61

	ColorBGRToHSVFull ColorConversionCode = 66

	ColorRGBToHSVFull ColorConversionCode = 67

	ColorBGRToHLSFull ColorConversionCode = 68

	ColorRGBToHLSFull ColorConversionCode = 69

	ColorHSVToBGRFull ColorConversionCode = 70

	ColorHSVToRGBFull ColorConversionCode = 71

	ColorHLSToBGRFull ColorConversionCode = 72

	ColorHLSToRGBFull ColorConversionCode = 73

	ColorLBGRToLab ColorConversionCode = 74

	ColorLRGBToLab ColorConversionCode = 75

	ColorLBGRToLuv ColorConversionCode = 76

	ColorLRGBToLuv ColorConversionCode = 77

	ColorLabToLBGR ColorConversionCode = 78

	ColorLabToLRGB ColorConversionCode = 79

	ColorLuvToLBGR ColorConversionCode = 80

	ColorLuvToLRGB ColorConversionCode = 81

	ColorBGRToYUV ColorConversionCode = 82

	ColorRGBToYUV ColorConversionCode = 83

	ColorYUVToBGR ColorConversionCode = 84

	ColorYUVToRGB ColorConversionCode = 85

	ColorYUVToRGBNV12 ColorConversionCode = 90

	ColorYUVToBGRNV12 ColorConversionCode = 91

	ColorYUVToRGBNV21 ColorConversionCode = 92

	ColorYUVToBGRNV21 ColorConversionCode = 93

	ColorYUVToRGBANV12 ColorConversionCode = 94

	ColorYUVToBGRANV12 ColorConversionCode = 95

	ColorYUVToRGBANV21 ColorConversionCode = 96

	ColorYUVToBGRANV21 ColorConversionCode = 97

	ColorYUVToRGBYV12 ColorConversionCode = 98
	ColorYUVToBGRYV12 ColorConversionCode = 99
	ColorYUVToRGBIYUV ColorConversionCode = 100
	ColorYUVToBGRIYUV ColorConversionCode = 101

	ColorYUVToRGBAYV12 ColorConversionCode = 102
	ColorYUVToBGRAYV12 ColorConversionCode = 103
	ColorYUVToRGBAIYUV ColorConversionCode = 104
	ColorYUVToBGRAIYUV ColorConversionCode = 105

	ColorYUVToGRAY420 ColorConversionCode = 106

	ColorYUVToRGBUYVY ColorConversionCode = 107
	ColorYUVToBGRUYVY ColorConversionCode = 108

	ColorYUVToRGBAUYVY ColorConversionCode = 111
	ColorYUVToBGRAUYVY ColorConversionCode = 112

	ColorYUVToRGBYUY2 ColorConversionCode = 115
	ColorYUVToBGRYUY2 ColorConversionCode = 116
	ColorYUVToRGBYVYU ColorConversionCode = 117
	ColorYUVToBGRYVYU ColorConversionCode = 118

	ColorYUVToRGBAYUY2 ColorConversionCode = 119
	ColorYUVToBGRAYUY2 ColorConversionCode = 120
	ColorYUVToRGBAYVYU ColorConversionCode = 121
	ColorYUVToBGRAYVYU ColorConversionCode = 122

	ColorYUVToGRAYUYVY ColorConversionCode = 123
	ColorYUVToGRAYYUY2 ColorConversionCode = 124

	ColorRGBATomRGBA ColorConversionCode = 125
	ColormRGBAToRGBA ColorConversionCode = 126

	ColorRGBToYUVI420 ColorConversionCode = 127
	ColorBGRToYUVI420 ColorConversionCode = 128

	ColorRGBAToYUVI420 ColorConversionCode = 129
	ColorBGRAToYUVI420 ColorConversionCode = 130
	ColorRGBToYUVYV12  ColorConversionCode = 131
	ColorBGRToYUVYV12  ColorConversionCode = 132
	ColorRGBAToYUVYV12 ColorConversionCode = 133
	ColorBGRAToYUVYV12 ColorConversionCode = 134

	ColorBayerBGToBGR ColorConversionCode = 46
	ColorBayerGBToBGR ColorConversionCode = 47
	ColorBayerRGToBGR ColorConversionCode = 48
	ColorBayerGRToBGR ColorConversionCode = 49

	ColorBayerBGToRGB ColorConversionCode = ColorBayerRGToBGR
	ColorBayerGBToRGB ColorConversionCode = ColorBayerGRToBGR
	ColorBayerRGToRGB ColorConversionCode = ColorBayerBGToBGR
	ColorBayerGRToRGB ColorConversionCode = ColorBayerGBToBGR

	ColorBayerBGToGRAY ColorConversionCode = 86
	ColorBayerGBToGRAY ColorConversionCode = 87
	ColorBayerRGToGRAY ColorConversionCode = 88
	ColorBayerGRToGRAY ColorConversionCode = 89

	ColorBayerBGToBGRVNG ColorConversionCode = 62
	ColorBayerGBToBGRVNG ColorConversionCode = 63
	ColorBayerRGToBGRVNG ColorConversionCode = 64
	ColorBayerGRToBGRVNG ColorConversionCode = 65

	ColorBayerBGToRGBVNG ColorConversionCode = ColorBayerRGToBGRVNG
	ColorBayerGBToRGBVNG ColorConversionCode = ColorBayerGRToBGRVNG
	ColorBayerRGToRGBVNG ColorConversionCode = ColorBayerBGToBGRVNG
	ColorBayerGRToRGBVNG ColorConversionCode = ColorBayerGBToBGRVNG

	ColorBayerBGToBGREA ColorConversionCode = 135
	ColorBayerGBToBGREA ColorConversionCode = 136
	ColorBayerRGToBGREA ColorConversionCode = 137
	ColorBayerGRToBGREA ColorConversionCode = 138

	ColorBayerBGToRGBEA ColorConversionCode = ColorBayerRGToBGREA
	ColorBayerGBToRGBEA ColorConversionCode = ColorBayerGRToBGREA
	ColorBayerRGToRGBEA ColorConversionCode = ColorBayerBGToBGREA
	ColorBayerGRToRGBEA ColorConversionCode = ColorBayerGBToBGREA

	ColorBayerBGToBGRA ColorConversionCode = 139
	ColorBayerGBToBGRA ColorConversionCode = 140
	ColorBayerRGToBGRA ColorConversionCode = 141
	ColorBayerGRToBGRA ColorConversionCode = 142

	ColorBayerBGToRGBA ColorConversionCode = ColorBayerRGToBGRA
	ColorBayerGBToRGBA ColorConversionCode = ColorBayerGRToBGRA
	ColorBayerRGToRGBA ColorConversionCode = ColorBayerBGToBGRA
	ColorBayerGRToRGBA ColorConversionCode = ColorBayerGBToBGRA

	ColorCOLORCVTMAX ColorConversionCode = 143
)

func (c ColorConversionCode) String() (r0 string) { return }

func (c HistCompMethod) String() (r0 string) { return }

func (c DistanceTransformLabelTypes) String() (r0 string) { return }

func (c DistanceTransformMasks) String() (r0 string) { return }

func (c RetrievalMode) String() (r0 string) { return }

func (c ContourApproximationMode) String() (r0 string) { return }

func (c ConnectedComponentsAlgorithmType) String() (r0 string) { return }

func (c ConnectedComponentsTypes) String() (r0 string) { return }

func (c TemplateMatchMode) String() (r0 string) { return }

func (c MorphShape) String() (r0 string) { return }

func (c MorphType) String() (r0 string) { return }

func (c BorderType) String() (r0 string) { return }

func (c GrabCutMode) String() (r0 string) { return }

func (c HoughMode) String() (r0 string) { return }

func (c ThresholdType) String() (r0 string) { return }

func (c AdaptiveThresholdType) String() (r0 string) { return }

func (c HersheyFont) String() (r0 string) { return }

func (c LineType) String() (r0 string) { return }

func (c InterpolationFlags) String() (r0 string) { return }

func (c ColormapTypes) String() (r0 string) { return }

func (c DistanceTypes) String() (r0 string) { return }

func (m *Mat) Close() (r0 error) { return }
