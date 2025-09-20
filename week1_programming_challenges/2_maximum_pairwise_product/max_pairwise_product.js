// by Alexander Nikolskiy

const readline = require('readline');
const rl = readline.createInterface({
    input: process.stdin,
    terminal: false
});

process.stdin.setEncoding('utf8');
rl.once('line', () => {
    rl.on('line', readLine);
});

function readLine (line) {
    const arr = line.toString().split(' ').map(Number);

    console.log(max(arr).toString());
    process.exit();
}

function max(arr) {
    // Handle edge cases
    if (arr.length < 2) {
        return 0n;
    }

    // Find the two largest numbers
    let max1 = BigInt(arr[0]);
    let max2 = BigInt(arr[1]);
    if (max1 < max2) {
        [max1, max2] = [max2, max1];
    }

    for (let i = 2; i < arr.length; i++) {
        const value = BigInt(arr[i]);
        if (value > max1) {
            max2 = max1;
            max1 = value;
        } else if (value > max2) {
            max2 = value;
        }
    }

    // Find the two smallest numbers
    let min1 = BigInt(arr[0]);
    let min2 = BigInt(arr[1]);
    if (min1 > min2) {
        [min1, min2] = [min2, min1];
    }

    for (let i = 2; i < arr.length; i++) {
        const value = BigInt(arr[i]);
        if (value < min1) {
            min2 = min1;
            min1 = value;
        } else if (value < min2) {
            min2 = value;
        }
    }

    // Compare product of two largest vs product of two smallest
    const productLargest = max1 * max2;
    const productSmallest = min1 * min2;

    return productLargest > productSmallest ? productLargest : productSmallest;
}

module.exports = max;
