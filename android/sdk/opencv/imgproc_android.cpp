//go:build android

#include "exception.h"
#include <opencv2/calib3d.hpp>
#include "imgproc.h"

double ArcLength(PointVector curve, bool is_closed) try {
    return cv::arcLength(*curve, is_closed);
} AGOV_CV_RECOVER({})

PointVector ApproxPolyDP(PointVector curve, double epsilon, bool closed) try {
    PointVector approxCurvePts = new std::vector<cv::Point>;
    cv::approxPolyDP(*curve, *approxCurvePts, epsilon, closed);

    return approxCurvePts;
} AGOV_CV_RECOVER({})

void CvtColor(Mat src, Mat dst, int code) try {
    cv::cvtColor(*src, *dst, code);
} AGOV_CV_RECOVER()

void Demosaicing(Mat src, Mat dst, int code) try {
    cv::demosaicing(*src, *dst, code);
} AGOV_CV_RECOVER()

void EqualizeHist(Mat src, Mat dst) try {
    cv::equalizeHist(*src, *dst);
} AGOV_CV_RECOVER()

void CalcHist(struct Mats mats, IntVector chans, Mat mask, Mat hist, IntVector sz, FloatVector rng, bool acc) try {
        std::vector<cv::Mat> images;

        for (int i = 0; i < mats.length; ++i) {
            images.push_back(*mats.mats[i]);
        }

        std::vector<int> channels;

        for (int i = 0, *v = chans.val; i < chans.length; ++v, ++i) {
            channels.push_back(*v);
        }

        std::vector<int> histSize;

        for (int i = 0, *v = sz.val; i < sz.length; ++v, ++i) {
            histSize.push_back(*v);
        }

        std::vector<float> ranges;

        float* f;
        int i;
        for (i = 0, f = rng.val; i < rng.length; ++f, ++i) {
            ranges.push_back(*f);
        }

        cv::calcHist(images, channels, *mask, *hist, histSize, ranges, acc);
} AGOV_CV_RECOVER()

void CalcBackProject(struct Mats mats, IntVector chans, Mat hist, Mat backProject, FloatVector rng, bool uniform)try {
        std::vector<cv::Mat> images;

        for (int i = 0; i < mats.length; ++i) {
            images.push_back(*mats.mats[i]);
        }

        std::vector<int> channels;
        for (int i = 0, *v = chans.val; i < chans.length; ++v, ++i) {
            channels.push_back(*v);
        }

        std::vector<float> ranges;

        float* f;
        int i;
        for (i = 0, f = rng.val; i < rng.length; ++f, ++i) {
            ranges.push_back(*f);
        }

        cv::calcBackProject(images, channels, *hist, *backProject, ranges, uniform);
} AGOV_CV_RECOVER()

double CompareHist(Mat hist1, Mat hist2, int method) try {
    return cv::compareHist(*hist1, *hist2, method);
} AGOV_CV_RECOVER({})

float EMD(Mat sig1, Mat sig2, int distType) try {
    return cv::EMD(*sig1, *sig2, distType);
} AGOV_CV_RECOVER({})

struct RotatedRect FitEllipse(PointVector pts)
try {
    cv::RotatedRect bRect = cv::fitEllipse(*pts);

    Rect r = {bRect.boundingRect().x, bRect.boundingRect().y, bRect.boundingRect().width, bRect.boundingRect().height};
    Point centrpt = {int(lroundf(bRect.center.x)), int(lroundf(bRect.center.y))};
    Size szsz = {int(lroundf(bRect.size.width)), int(lroundf(bRect.size.height))};

    cv::Point2f* pts4 = new cv::Point2f[4];
    bRect.points(pts4);
    Point* rpts = new Point[4];
    for (size_t j = 0; j < 4; j++) {
        Point pt = {int(lroundf(pts4[j].x)), int(lroundf(pts4[j].y))};
        rpts[j] = pt;
    }

    delete[] pts4;

    RotatedRect rotRect = {Points{rpts, 4}, r, centrpt, szsz, bRect.angle};
    return rotRect;
} AGOV_CV_RECOVER({})

void ConvexHull(PointVector points, Mat hull, bool clockwise, bool returnPoints) try {
    cv::convexHull(*points, *hull, clockwise, returnPoints);
} AGOV_CV_RECOVER()

void ConvexityDefects(PointVector points, Mat hull, Mat result) try {
    cv::convexityDefects(*points, *hull, *result);
} AGOV_CV_RECOVER()

void BilateralFilter(Mat src, Mat dst, int d, double sc, double ss) try {
    cv::bilateralFilter(*src, *dst, d, sc, ss);
} AGOV_CV_RECOVER()

void Blur(Mat src, Mat dst, Size ps) try {
    cv::Size sz(ps.width, ps.height);
    cv::blur(*src, *dst, sz);
} AGOV_CV_RECOVER()

void BoxFilter(Mat src, Mat dst, int ddepth, Size ps) try {
    cv::Size sz(ps.width, ps.height);
    cv::boxFilter(*src, *dst, ddepth, sz);
} AGOV_CV_RECOVER()

void SqBoxFilter(Mat src, Mat dst, int ddepth, Size ps) try {
    cv::Size sz(ps.width, ps.height);
    cv::sqrBoxFilter(*src, *dst, ddepth, sz);
} AGOV_CV_RECOVER()

void Dilate(Mat src, Mat dst, Mat kernel) try {
    cv::dilate(*src, *dst, *kernel);
} AGOV_CV_RECOVER()

void DilateWithParams(Mat src, Mat dst, Mat kernel, Point anchor, int iterations, int borderType, Scalar borderValue) try {
    cv::Point pt1(anchor.x, anchor.y);
    cv::Scalar c = cv::Scalar(borderValue.val1, borderValue.val2, borderValue.val3, borderValue.val4);

    cv::dilate(*src, *dst, *kernel, pt1, iterations, borderType, c);
} AGOV_CV_RECOVER()

void DistanceTransform(Mat src, Mat dst, Mat labels, int distanceType, int maskSize, int labelType) try {
    cv::distanceTransform(*src, *dst, *labels, distanceType, maskSize, labelType);
} AGOV_CV_RECOVER()

void Erode(Mat src, Mat dst, Mat kernel) try {
    cv::erode(*src, *dst, *kernel);
} AGOV_CV_RECOVER()

void ErodeWithParams(Mat src, Mat dst, Mat kernel, Point anchor, int iterations, int borderType) try {
    cv::Point pt1(anchor.x, anchor.y);

    cv::erode(*src, *dst, *kernel, pt1, iterations, borderType, cv::morphologyDefaultBorderValue());
} AGOV_CV_RECOVER()

void ErodeWithParamsAndBorderValue(Mat src, Mat dst, Mat kernel, Point anchor, int iterations, int borderType, Scalar borderValue) try {
    cv::Point pt1(anchor.x, anchor.y);
    cv::Scalar c = cv::Scalar(borderValue.val1, borderValue.val2, borderValue.val3, borderValue.val4);

    cv::erode(*src, *dst, *kernel, pt1, iterations, borderType, c);
} AGOV_CV_RECOVER()


void MatchTemplate(Mat image, Mat templ, Mat result, int method, Mat mask) try {
    cv::matchTemplate(*image, *templ, *result, method, *mask);
} AGOV_CV_RECOVER()

struct Moment Moments(Mat src, bool binaryImage) try {
    cv::Moments m = cv::moments(*src, binaryImage);
    Moment mom = {m.m00, m.m10, m.m01, m.m20, m.m11, m.m02, m.m30, m.m21, m.m12, m.m03,
                  m.mu20, m.mu11, m.mu02, m.mu30, m.mu21, m.mu12, m.mu03,
                  m.nu20, m.nu11, m.nu02, m.nu30, m.nu21, m.nu12, m.nu03
                 };
    return mom;
} AGOV_CV_RECOVER({})

void PyrDown(Mat src, Mat dst, Size size, int borderType) try {
    cv::Size cvSize(size.width, size.height);
    cv::pyrDown(*src, *dst, cvSize, borderType);
} AGOV_CV_RECOVER()

void PyrUp(Mat src, Mat dst, Size size, int borderType) try {
    cv::Size cvSize(size.width, size.height);
    cv::pyrUp(*src, *dst, cvSize, borderType);
} AGOV_CV_RECOVER()

struct Rect BoundingRect(PointVector pts) try {
    cv::Rect bRect = cv::boundingRect(*pts);
    Rect r = {bRect.x, bRect.y, bRect.width, bRect.height};
    return r;
} AGOV_CV_RECOVER({})

void BoxPoints(RotatedRect rect, Mat boxPts)try {
    cv::Point2f centerPt(rect.center.x , rect.center.y);
    cv::Size2f rSize(rect.size.width, rect.size.height);
    cv::RotatedRect rotatedRectangle(centerPt, rSize, rect.angle);
    cv::boxPoints(rotatedRectangle, *boxPts);
} AGOV_CV_RECOVER()

void BoxPoints2f(RotatedRect2f rect, Mat boxPts)try {
    cv::Point2f centerPt(rect.center.x , rect.center.y);
    cv::Size2f rSize(rect.size.width, rect.size.height);
    cv::RotatedRect rotatedRectangle(centerPt, rSize, rect.angle);
    cv::boxPoints(rotatedRectangle, *boxPts);
} AGOV_CV_RECOVER()

double ContourArea(PointVector pts) try {
    return cv::contourArea(*pts);
} AGOV_CV_RECOVER({})

struct RotatedRect MinAreaRect(PointVector pts)try {
    cv::RotatedRect cvrect = cv::minAreaRect(*pts);

    Point* rpts = new Point[4];
    cv::Point2f* pts4 = new cv::Point2f[4];
    cvrect.points(pts4);

    for (size_t j = 0; j < 4; j++) {
        Point pt = {int(lroundf(pts4[j].x)), int(lroundf(pts4[j].y))};
        rpts[j] = pt;
    }

    delete[] pts4;

    cv::Rect bRect = cvrect.boundingRect();
    Rect r = {bRect.x, bRect.y, bRect.width, bRect.height};
    Point centrpt = {int(lroundf(cvrect.center.x)), int(lroundf(cvrect.center.y))};
    Size szsz = {int(lroundf(cvrect.size.width)), int(lroundf(cvrect.size.height))};

    RotatedRect retrect = {(Contour){rpts, 4}, r, centrpt, szsz, cvrect.angle};
    return retrect;
} AGOV_CV_RECOVER({})

struct RotatedRect2f MinAreaRect2f(PointVector pts)try {
    cv::RotatedRect cvrect = cv::minAreaRect(*pts);

    Point2f* rpts = new Point2f[4];
    cv::Point2f* pts4 = new cv::Point2f[4];
    cvrect.points(pts4);

    for (size_t j = 0; j < 4; j++) {
        Point2f pt = {pts4[j].x, pts4[j].y};
        rpts[j] = pt;
    }

    delete[] pts4;

    cv::Rect bRect = cvrect.boundingRect();
    Rect r = {bRect.x, bRect.y, bRect.width, bRect.height};
    Point2f centrpt = {cvrect.center.x, cvrect.center.y};
    Size2f szsz = {cvrect.size.width, cvrect.size.height};

    RotatedRect2f retrect = {(Contour2f){rpts, 4}, r, centrpt, szsz, cvrect.angle};
    return retrect;
} AGOV_CV_RECOVER({})

void MinEnclosingCircle(PointVector pts, Point2f* center, float* radius)try {
    cv::Point2f center2f;
    cv::minEnclosingCircle(*pts, center2f, *radius);
    center->x = center2f.x;
    center->y = center2f.y;
} AGOV_CV_RECOVER()

PointsVector FindContours(Mat src, Mat hierarchy, int mode, int method) try {
    PointsVector contours = new std::vector<std::vector<cv::Point> >;
    cv::findContours(*src, *contours, *hierarchy, mode, method);

    return contours;
} AGOV_CV_RECOVER({})

double PointPolygonTest(PointVector pts, Point pt, bool measureDist) try {
	cv::Point2f pt1(pt.x, pt.y);

  return cv::pointPolygonTest(*pts, pt1, measureDist);
} AGOV_CV_RECOVER({})

int ConnectedComponents(Mat src, Mat labels, int connectivity, int ltype, int ccltype)try {
    return cv::connectedComponents(*src, *labels, connectivity, ltype, ccltype);
} AGOV_CV_RECOVER({})


int ConnectedComponentsWithStats(Mat src, Mat labels, Mat stats, Mat centroids,
    int connectivity, int ltype, int ccltype)try {
    return cv::connectedComponentsWithStats(*src, *labels, *stats, *centroids, connectivity, ltype, ccltype);
} AGOV_CV_RECOVER({})

Mat GetStructuringElement(int shape, Size ksize) try {
    cv::Size sz(ksize.width, ksize.height);
    return new cv::Mat(cv::getStructuringElement(shape, sz));
} AGOV_CV_RECOVER({})

Scalar MorphologyDefaultBorderValue()try {
    cv::Scalar cs = cv::morphologyDefaultBorderValue();
    return (Scalar){cs[0],cs[1],cs[2],cs[3]};
} AGOV_CV_RECOVER({})

void MorphologyEx(Mat src, Mat dst, int op, Mat kernel) try {
    cv::morphologyEx(*src, *dst, op, *kernel);
} AGOV_CV_RECOVER()

void MorphologyExWithParams(Mat src, Mat dst, int op, Mat kernel, Point pt, int iterations, int borderType) try {
    cv::Point pt1(pt.x, pt.y);
    cv::morphologyEx(*src, *dst, op, *kernel, pt1, iterations, borderType);
} AGOV_CV_RECOVER()

void GaussianBlur(Mat src, Mat dst, Size ps, double sX, double sY, int bt) try {
    cv::Size sz(ps.width, ps.height);
    cv::GaussianBlur(*src, *dst, sz, sX, sY, bt);
} AGOV_CV_RECOVER()

Mat GetGaussianKernel(int ksize, double sigma, int ktype)try {
    return new cv::Mat(cv::getGaussianKernel(ksize, sigma, ktype));
} AGOV_CV_RECOVER({})

void Laplacian(Mat src, Mat dst, int dDepth, int kSize, double scale, double delta,
               int borderType) try {
    cv::Laplacian(*src, *dst, dDepth, kSize, scale, delta, borderType);
} AGOV_CV_RECOVER()

void Scharr(Mat src, Mat dst, int dDepth, int dx, int dy, double scale, double delta,
            int borderType) try {
    cv::Scharr(*src, *dst, dDepth, dx, dy, scale, delta, borderType);
} AGOV_CV_RECOVER()

void MedianBlur(Mat src, Mat dst, int ksize) try {
    cv::medianBlur(*src, *dst, ksize);
} AGOV_CV_RECOVER()

void Canny(Mat src, Mat edges, double t1, double t2) try {
    cv::Canny(*src, *edges, t1, t2);
} AGOV_CV_RECOVER()

void CornerSubPix(Mat img, Mat corners, Size winSize, Size zeroZone, TermCriteria criteria) try {
    cv::Size wsz(winSize.width, winSize.height);
    cv::Size zsz(zeroZone.width, zeroZone.height);
    cv::cornerSubPix(*img, *corners, wsz, zsz, *criteria);
} AGOV_CV_RECOVER()

void GoodFeaturesToTrack(Mat img, Mat corners, int maxCorners, double quality, double minDist) try {
    cv::goodFeaturesToTrack(*img, *corners, maxCorners, quality, minDist);
} AGOV_CV_RECOVER()

void GrabCut(Mat img, Mat mask, Rect r, Mat bgdModel, Mat fgdModel, int iterCount, int mode) try {
    cv::Rect cvRect = cv::Rect(r.x, r.y, r.width, r.height);
    cv::grabCut(*img, *mask, cvRect, *bgdModel, *fgdModel, iterCount, mode);
} AGOV_CV_RECOVER()

void HoughCircles(Mat src, Mat circles, int method, double dp, double minDist) try {
    cv::HoughCircles(*src, *circles, method, dp, minDist);
} AGOV_CV_RECOVER()

void HoughCirclesWithParams(Mat src, Mat circles, int method, double dp, double minDist,
                            double param1, double param2, int minRadius, int maxRadius) try {
    cv::HoughCircles(*src, *circles, method, dp, minDist, param1, param2, minRadius, maxRadius);
} AGOV_CV_RECOVER()

void HoughLines(Mat src, Mat lines, double rho, double theta, int threshold) try {
    cv::HoughLines(*src, *lines, rho, theta, threshold);
} AGOV_CV_RECOVER()

void HoughLinesP(Mat src, Mat lines, double rho, double theta, int threshold) try {
    cv::HoughLinesP(*src, *lines, rho, theta, threshold);
} AGOV_CV_RECOVER()

void HoughLinesPWithParams(Mat src, Mat lines, double rho, double theta, int threshold, double minLineLength, double maxLineGap) try {
    cv::HoughLinesP(*src, *lines, rho, theta, threshold, minLineLength, maxLineGap);
} AGOV_CV_RECOVER()

void HoughLinesPointSet(Mat points, Mat lines, int linesMax, int threshold,
                        double minRho, double  maxRho, double rhoStep,
                        double minTheta, double maxTheta, double thetaStep) try {
    cv::HoughLinesPointSet(*points, *lines, linesMax, threshold,
                           minRho, maxRho, rhoStep, minTheta, maxTheta, thetaStep );
} AGOV_CV_RECOVER()

void Integral(Mat src, Mat sum, Mat sqsum, Mat tilted) try {
    cv::integral(*src, *sum, *sqsum, *tilted);
} AGOV_CV_RECOVER()

double Threshold(Mat src, Mat dst, double thresh, double maxvalue, int typ) try {
    return cv::threshold(*src, *dst, thresh, maxvalue, typ);
} AGOV_CV_RECOVER({})

void AdaptiveThreshold(Mat src, Mat dst, double maxValue, int adaptiveMethod, int thresholdType,
                       int blockSize, double c) try {
    cv::adaptiveThreshold(*src, *dst, maxValue, adaptiveMethod, thresholdType, blockSize, c);
} AGOV_CV_RECOVER()

void ArrowedLine(Mat img, Point pt1, Point pt2, Scalar color, int thickness) try {
    cv::Point p1(pt1.x, pt1.y);
    cv::Point p2(pt2.x, pt2.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::arrowedLine(*img, p1, p2, c, thickness);
} AGOV_CV_RECOVER()

bool ClipLine(Size imgSize, Point pt1, Point pt2) try {
	cv::Size sz(imgSize.width, imgSize.height);
	cv::Point p1(pt1.x, pt1.y);
	cv::Point p2(pt2.x, pt2.y);

	return	cv::clipLine(sz, p1, p2);
} AGOV_CV_RECOVER({})

void Circle(Mat img, Point center, int radius, Scalar color, int thickness) try {
    cv::Point p1(center.x, center.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::circle(*img, p1, radius, c, thickness);
} AGOV_CV_RECOVER()

void CircleWithParams(Mat img, Point center, int radius, Scalar color, int thickness, int lineType, int shift) try {
    cv::Point p1(center.x, center.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::circle(*img, p1, radius, c, thickness, lineType, shift);
} AGOV_CV_RECOVER()

void Ellipse(Mat img, Point center, Point axes, double angle, double
             startAngle, double endAngle, Scalar color, int thickness) try {
    cv::Point p1(center.x, center.y);
    cv::Point p2(axes.x, axes.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::ellipse(*img, p1, p2, angle, startAngle, endAngle, c, thickness);
} AGOV_CV_RECOVER()

void EllipseWithParams(Mat img, Point center, Point axes, double angle, double
             startAngle, double endAngle, Scalar color, int thickness, int lineType, int shift) try {
    cv::Point p1(center.x, center.y);
    cv::Point p2(axes.x, axes.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::ellipse(*img, p1, p2, angle, startAngle, endAngle, c, thickness, lineType, shift);
} AGOV_CV_RECOVER()

void Line(Mat img, Point pt1, Point pt2, Scalar color, int thickness) try {
    cv::Point p1(pt1.x, pt1.y);
    cv::Point p2(pt2.x, pt2.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::line(*img, p1, p2, c, thickness);
} AGOV_CV_RECOVER()

void Rectangle(Mat img, Rect r, Scalar color, int thickness) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::rectangle(
        *img,
        cv::Point(r.x, r.y),
        cv::Point(r.x + r.width, r.y + r.height),
        c,
        thickness,
        cv::LINE_AA
    );
} AGOV_CV_RECOVER()

void RectangleWithParams(Mat img, Rect r, Scalar color, int thickness, int lineType, int shift) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::rectangle(
        *img,
        cv::Point(r.x, r.y),
        cv::Point(r.x + r.width, r.y + r.height),
        c,
        thickness,
        lineType,
        shift
    );
} AGOV_CV_RECOVER()

void FillPoly(Mat img, PointsVector pts, Scalar color) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::fillPoly(*img, *pts, c);
} AGOV_CV_RECOVER()

void FillPolyWithParams(Mat img, PointsVector pts, Scalar color, int lineType, int shift, Point offset) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::fillPoly(*img, *pts, c, lineType, shift, cv::Point(offset.x, offset.y));
} AGOV_CV_RECOVER()

void Polylines(Mat img, PointsVector pts, bool isClosed, Scalar color,int thickness) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);

    cv::polylines(*img, *pts, isClosed, c, thickness);
} AGOV_CV_RECOVER()

struct Size GetTextSize(const char* text, int fontFace, double fontScale, int thickness) try {
    return GetTextSizeWithBaseline(text, fontFace, fontScale, thickness, NULL);
} AGOV_CV_RECOVER({})

struct Size GetTextSizeWithBaseline(const char* text, int fontFace, double fontScale, int thickness, int* baesline) try {
    cv::Size sz = cv::getTextSize(text, fontFace, fontScale, thickness, baesline);
    Size size = {sz.width, sz.height};
    return size;
} AGOV_CV_RECOVER({})

void PutText(Mat img, const char* text, Point org, int fontFace, double fontScale,
             Scalar color, int thickness) try {
    cv::Point pt(org.x, org.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::putText(*img, text, pt, fontFace, fontScale, c, thickness);
} AGOV_CV_RECOVER()

void PutTextWithParams(Mat img, const char* text, Point org, int fontFace, double fontScale,
                       Scalar color, int thickness, int lineType, bool bottomLeftOrigin) try {
    cv::Point pt(org.x, org.y);
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::putText(*img, text, pt, fontFace, fontScale, c, thickness, lineType, bottomLeftOrigin);
} AGOV_CV_RECOVER()

void Resize(Mat src, Mat dst, Size dsize, double fx, double fy, int interp) try {
    cv::Size sz(dsize.width, dsize.height);
    cv::resize(*src, *dst, sz, fx, fy, interp);
} AGOV_CV_RECOVER()

void GetRectSubPix(Mat src, Size patchSize, Point center, Mat dst) try {
    cv::Size sz(patchSize.width, patchSize.height);
    cv::Point pt(center.x, center.y);
    cv::getRectSubPix(*src, sz, pt, *dst);
} AGOV_CV_RECOVER()

Mat GetRotationMatrix2D(Point center, double angle, double scale) try {
    cv::Point pt(center.x, center.y);
    return new  cv::Mat(cv::getRotationMatrix2D(pt, angle, scale));
} AGOV_CV_RECOVER({})

void WarpAffine(Mat src, Mat dst, Mat m, Size dsize) try {
    cv::Size sz(dsize.width, dsize.height);
    cv::warpAffine(*src, *dst, *m, sz);
} AGOV_CV_RECOVER()

void WarpAffineWithParams(Mat src, Mat dst, Mat rot_mat, Size dsize, int flags, int borderMode,
                          Scalar borderValue) try {
    cv::Size sz(dsize.width, dsize.height);
    cv::Scalar c = cv::Scalar(borderValue.val1, borderValue.val2, borderValue.val3, borderValue.val4);
    cv::warpAffine(*src, *dst, *rot_mat, sz, flags, borderMode, c);
} AGOV_CV_RECOVER()

void WarpPerspective(Mat src, Mat dst, Mat m, Size dsize) try {
    cv::Size sz(dsize.width, dsize.height);
    cv::warpPerspective(*src, *dst, *m, sz);
} AGOV_CV_RECOVER()

void WarpPerspectiveWithParams(Mat src, Mat dst, Mat rot_mat, Size dsize, int flags, int borderMode,
                               Scalar borderValue) try {
    cv::Size sz(dsize.width, dsize.height);
    cv::Scalar c = cv::Scalar(borderValue.val1, borderValue.val2, borderValue.val3, borderValue.val4);
    cv::warpPerspective(*src, *dst, *rot_mat, sz, flags, borderMode, c);
} AGOV_CV_RECOVER()

void Watershed(Mat image, Mat markers) try {
    cv::watershed(*image, *markers);
} AGOV_CV_RECOVER()

void ApplyColorMap(Mat src, Mat dst, int colormap) try {
    cv::applyColorMap(*src, *dst, colormap);
} AGOV_CV_RECOVER()

void ApplyCustomColorMap(Mat src, Mat dst, Mat colormap) try {
    cv::applyColorMap(*src, *dst, *colormap);
} AGOV_CV_RECOVER()

Mat GetPerspectiveTransform(PointVector src, PointVector dst) try {
    std::vector<cv::Point2f> src_pts;
    copyPointVectorToPoint2fVector(src, &src_pts);

    std::vector<cv::Point2f> dst_pts;
    copyPointVectorToPoint2fVector(dst, &dst_pts);

    return new cv::Mat(cv::getPerspectiveTransform(src_pts, dst_pts));
} AGOV_CV_RECOVER({})

Mat GetPerspectiveTransform2f(Point2fVector src, Point2fVector dst) try {
    return new cv::Mat(cv::getPerspectiveTransform(*src, *dst));
} AGOV_CV_RECOVER({})

Mat GetAffineTransform(PointVector src, PointVector dst) try {
    std::vector<cv::Point2f> src_pts;
    copyPointVectorToPoint2fVector(src, &src_pts);

    std::vector<cv::Point2f> dst_pts;
    copyPointVectorToPoint2fVector(dst, &dst_pts);

    return new cv::Mat(cv::getAffineTransform(src_pts, dst_pts));
} AGOV_CV_RECOVER({})

Mat GetAffineTransform2f(Point2fVector src, Point2fVector dst) try {
    return new cv::Mat(cv::getAffineTransform(*src, *dst));
} AGOV_CV_RECOVER({})

Mat FindHomography(Mat src, Mat dst, int method, double ransacReprojThreshold, Mat mask, const int maxIters, const double confidence) try {
    return new cv::Mat(cv::findHomography(*src, *dst, method, ransacReprojThreshold, *mask, maxIters, confidence));
} AGOV_CV_RECOVER({})

void DrawContours(Mat src, PointsVector contours, int contourIdx, Scalar color, int thickness) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::drawContours(*src, *contours, contourIdx, c, thickness);
} AGOV_CV_RECOVER()

void DrawContoursWithParams(Mat src, PointsVector contours, int contourIdx, Scalar color, int thickness, int lineType, Mat hierarchy, int maxLevel, Point offset) try {
    cv::Scalar c = cv::Scalar(color.val1, color.val2, color.val3, color.val4);
    cv::Point offsetPt(offset.x, offset.y);

    std::vector<cv::Vec4i> vecHierarchy;
    if (hierarchy->empty() == 0) {
        for (int j = 0; j < hierarchy->cols; ++j) {
            vecHierarchy.push_back(hierarchy->at<cv::Vec4i>(0, j));
        }
    }
    cv::drawContours(*src, *contours, contourIdx, c, thickness, lineType, vecHierarchy, maxLevel, offsetPt);
} AGOV_CV_RECOVER()

void Sobel(Mat src, Mat dst, int ddepth, int dx, int dy, int ksize, double scale, double delta, int borderType) try {
	cv::Sobel(*src, *dst, ddepth, dx, dy, ksize, scale, delta, borderType);
} AGOV_CV_RECOVER()

void SpatialGradient(Mat src, Mat dx, Mat dy, int ksize, int borderType) try {
	cv::spatialGradient(*src, *dx, *dy, ksize, borderType);
} AGOV_CV_RECOVER()


void Remap(Mat src, Mat dst, Mat map1, Mat map2, int interpolation, int borderMode, Scalar borderValue) try {
        cv::Scalar c = cv::Scalar(borderValue.val1, borderValue.val2, borderValue.val3, borderValue.val4);
        cv::remap(*src, *dst, *map1, *map2, interpolation, borderMode, c);
} AGOV_CV_RECOVER()

void Filter2D(Mat src, Mat dst, int ddepth, Mat kernel, Point anchor, double delta, int borderType) try {
        cv::Point anchorPt(anchor.x, anchor.y);
        cv::filter2D(*src, *dst, ddepth, *kernel, anchorPt, delta, borderType);
} AGOV_CV_RECOVER()

void SepFilter2D(Mat src, Mat dst, int ddepth, Mat kernelX, Mat kernelY, Point anchor, double delta, int borderType) try {
	cv::Point anchorPt(anchor.x, anchor.y);
	cv::sepFilter2D(*src, *dst, ddepth, *kernelX, *kernelY, anchorPt, delta, borderType);
} AGOV_CV_RECOVER()

void LogPolar(Mat src, Mat dst, Point center, double m, int flags) try {
	cv::Point2f centerPt(center.x, center.y);
	cv::logPolar(*src, *dst, centerPt, m, flags);
} AGOV_CV_RECOVER()

void FitLine(PointVector pts, Mat line, int distType, double param, double reps, double aeps) try {
	cv::fitLine(*pts, *line, distType, param, reps, aeps);
} AGOV_CV_RECOVER()

void LinearPolar(Mat src, Mat dst, Point center, double maxRadius, int flags) try {
	cv::Point2f centerPt(center.x, center.y);
	cv::linearPolar(*src, *dst, centerPt, maxRadius, flags);
} AGOV_CV_RECOVER()

double MatchShapes(PointVector contour1, PointVector contour2, int method, double parameter) try {
    return cv::matchShapes(*contour1, *contour2, method, parameter);
} AGOV_CV_RECOVER({})

CLAHE CLAHE_Create() try {
    return new cv::Ptr<cv::CLAHE>(cv::createCLAHE());
} AGOV_CV_RECOVER({})

CLAHE CLAHE_CreateWithParams(double clipLimit, Size tileGridSize) try {
    cv::Size sz(tileGridSize.width, tileGridSize.height);
    return new cv::Ptr<cv::CLAHE>(cv::createCLAHE(clipLimit, sz));
} AGOV_CV_RECOVER({})

void CLAHE_Close(CLAHE c) try {
    delete c;
} AGOV_CV_RECOVER()

void CLAHE_Apply(CLAHE c, Mat src, Mat dst) try {
    (*c)->apply(*src, *dst);
} AGOV_CV_RECOVER()

void InvertAffineTransform(Mat src, Mat dst) try {
	cv::invertAffineTransform(*src, *dst);
} AGOV_CV_RECOVER()

Point2f PhaseCorrelate(Mat src1, Mat src2, Mat window, double* response) try {
    cv::Point2d result = cv::phaseCorrelate(*src1, *src2, *window, response);

    Point2f result2f = {
        .x = float(result.x),
        .y = float(result.y),
    };
    return result2f;
} AGOV_CV_RECOVER({})

void CreateHanningWindow(Mat dst, Size size, int typ) try {
    cv::Size sz(size.width, size.height);
    cv::createHanningWindow(*dst, sz, typ);
} AGOV_CV_RECOVER()

void Mat_Accumulate(Mat src, Mat dst) try {
    cv::accumulate(*src, *dst);
} AGOV_CV_RECOVER()
void Mat_AccumulateWithMask(Mat src, Mat dst, Mat mask) try {
    cv::accumulate(*src, *dst, *mask);
} AGOV_CV_RECOVER()

void Mat_AccumulateSquare(Mat src, Mat dst) try {
    cv::accumulateSquare(*src, *dst);
} AGOV_CV_RECOVER()

void Mat_AccumulateSquareWithMask(Mat src, Mat dst, Mat mask) try {
    cv::accumulateSquare(*src, *dst, *mask);
} AGOV_CV_RECOVER()

void Mat_AccumulateProduct(Mat src1, Mat src2, Mat dst) try {
    cv::accumulateProduct(*src1, *src2, *dst);
} AGOV_CV_RECOVER()

void Mat_AccumulateProductWithMask(Mat src1, Mat src2, Mat dst, Mat mask) try {
    cv::accumulateProduct(*src1, *src2, *dst, *mask);
} AGOV_CV_RECOVER()

void Mat_AccumulatedWeighted(Mat src, Mat dst, double alpha) try {
    cv::accumulateWeighted(*src, *dst, alpha);
} AGOV_CV_RECOVER()

void Mat_AccumulatedWeightedWithMask(Mat src, Mat dst, double alpha, Mat mask) try {
    cv::accumulateWeighted(*src, *dst, alpha, *mask);
} AGOV_CV_RECOVER()
