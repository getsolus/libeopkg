# eopkg files index XML

Optional supplemental index, it records the files provided by each
package so files belonging to packages which are not installed can be searched.
It may be downloaded separately from the main index.

## Top-Level: PISI

```
<PISI>
    <Packages>
        ... one or more
```

## Package

``` XML
<Package>
    <Name>nano
    <Version>4.7
        ... optional
    <Release>118
        ... optional
    <Files>
        ... omitted when the package has no files
        <File>usr/bin/nano
            ... one or more, relative to the filesystem root
```
