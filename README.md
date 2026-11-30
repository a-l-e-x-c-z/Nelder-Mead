# Nelder-Mead
Nelder-Mead minimization method for multiparameter function

### Minimum search of paraboloid function z = (x-6.6)^2 + (y-18)^2 

![Nelder-Mead](nelder-mead-x2-y2.png)


### API

Starting values of function parameters:

```
std::vector<double> start{-12.0, 65.0};
```

Output optimalized  parameters:

```
std::vector<double> output;
```

Class instantiation with start parameters and function pointer:

```
NelderMead<double> minimizer(start, paraboloid);
```

Set the minimization error:

```
minimizer.setError(1e-8);
```

Run the minimizer:

```
minimizer.minimize(output);
```

### Golang implementation

Rewrite of the C++ Nelder-Mead to golang.

```
go run nelder-mead.go
```


### Doc

[https://en.wikipedia.org/wiki/Nelder%E2%80%93Mead_method]
[https://people.duke.edu/~hpgavin/SystemID/CourseNotes/Nelder-Mead-2D.pdf]
