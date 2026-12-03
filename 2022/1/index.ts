import * as R from 'ramda'


const a = (input: string): string => {
    return R.pipe(
        R.split("\n\n"),
        R.map(
            R.pipe(
                R.split("\n"),
                R.map(
                    parseInt
                ),
                R.sum
            )
        ),
        R.sort((x: number, y: number) => y - x)
    )(input)[0].toString()
}

const b = (input: string): string => {
    return R.pipe(
        R.split("\n\n"),
        R.map(
            R.pipe(
                R.split("\n"),
                R.map(
                    parseInt
                ),
                R.sum
            )
        ),
        R.sort((x: number, y: number) => y - x),
        (sums: number[]) => R.take(3, sums),
        R.sum
    )(input).toString()
}

export default {
    a,
    b
}