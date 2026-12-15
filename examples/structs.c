#include <stdio.h>
#include <math.h>

typedef struct {
    double x;
    double y;
} Point;

double distance(Point a, Point b) {
    double dx = a.x - b.x;
    double dy = a.y - b.y;
    return sqrt(dx * dx + dy * dy);
}

int main(void) {
    Point p1 = {.x = 0.0, .y = 0.0};
    Point p2 = {.x = 3.0, .y = 4.0};
    printf("distance = %.2f\n", distance(p1, p2));
    return 0;
}
