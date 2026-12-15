#include <stdio.h>
#include <math.h>

#define PI 3.14159265
#define SQUARE(x) ((x) * (x))

int main(void) {
    double r = 5.0;
    double area = PI * SQUARE(r);
    printf("radius=%.1f area=%.2f sqrt=%.2f\n", r, area, sqrt(area));

    int grade = 2;
    switch (grade) {
    case 1:
        printf("first\n");
        break;
    case 2:
        printf("second\n");
        break;
    default:
        printf("other\n");
        break;
    }
    return 0;
}
